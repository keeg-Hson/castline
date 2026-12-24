// Command dashboard runs a loopback-only fictional inventory.
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	inventory "example.com/inventorydemo"
)

//go:embed index.html
var page string

const version = "v0.7.0-rc.1"

//go:embed logo.webp.b64
var logo string

type workspace struct {
	mu      sync.Mutex
	name    string
	saved   bool
	session *inventory.Session
	draft   inventory.Registration
	batch   []inventory.Registration
	ticket  string
	revoke  string
}

type input struct {
	Format   string
	Data     string
	Asset    *inventory.Asset
	Revision int64
	OT       inventory.OT
	Action   string
	ID       string
	Label    string
	Ticket   string
}

type result struct {
	Rows       []fileRow `json:",omitempty"`
	File       string    `json:",omitempty"`
	Assets     map[string]inventory.Asset
	DraftAsset inventory.Asset
	OT         map[string]inventory.OT
	DraftOT    inventory.OT
	Expiry     int64
	Name       string
	Saved      bool
	Records    []inventory.Record
	History    []inventory.Event
	Preview    *inventory.Record
	Ticket     string
}

var errStale = errors.New("the preview is out of date")

func (p *workspace) handle(in input) (result, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := result{Name: p.name, Saved: p.saved, Expiry: p.session.ExpiresAt().UnixMilli()}
	s := p.session
	switch in.Action {
	case "list", "export":
	case "review-import":
		p.batch, p.ticket, p.revoke, p.draft = nil, "", "", inventory.Registration{}
		rows, err := decodeFile(in.Format, in.Data)
		if err != nil {
			return out, err
		}
		drafts, err := reviewFile(s, rows)
		if err != nil {
			return out, err
		}
		key, err := inventory.NewDemoKey()
		if err != nil {
			return out, err
		}
		p.batch, p.ticket = drafts, hex.EncodeToString(key[:])
		out.Rows, out.Ticket = rows, p.ticket
	case "review-revoke":
		label, err := s.Label(in.ID)
		if err != nil {
			return out, err
		}
		events, err := s.History()
		if err != nil {
			return out, err
		}
		for _, event := range events {
			if event.ID == in.ID && event.Action == "Revoked" {
				return out, inventory.ErrRevoked
			}
		}
		key, err := inventory.NewDemoKey()
		if err != nil {
			return out, err
		}
		p.batch = nil
		p.draft = inventory.Registration{}
		p.revoke, p.ticket = in.ID, hex.EncodeToString(key[:])
		out.Preview = &inventory.Record{ID: in.ID, Label: label}
		out.Ticket = p.ticket
	case "review", "review-edit":
		if len(in.Label) > 160 || strings.ContainsAny(in.Label, "\r\n\t") {
			return out, inventory.ErrInvalidRecord
		}
		record := inventory.Record{ID: in.ID, Label: strings.TrimSpace(in.Label)}
		var draft inventory.Registration
		var err error
		if in.Action == "review-edit" {
			draft, err = s.ReviewAssetEdit(record, in.OT, in.Asset, in.Revision)
		} else {
			var asset inventory.Asset
			if in.Asset != nil {
				asset = *in.Asset
			}
			draft, err = s.ReviewAsset(record, in.OT, asset)
		}
		if err != nil {
			return out, err
		}
		r, ot, asset, err := s.PreviewAsset(draft)
		if err != nil {
			return out, err
		}
		key, err := inventory.NewDemoKey()
		if err != nil {
			return out, err
		}
		p.batch = nil
		p.revoke = ""
		p.draft, p.ticket = draft, hex.EncodeToString(key[:])
		out.Preview, out.Ticket, out.DraftOT, out.DraftAsset = &r, p.ticket, ot, asset
	case "approve", "cancel", "revoke", "approve-import":
		if in.Ticket == "" || in.Ticket != p.ticket {
			return out, errStale
		}
		if in.Action != "cancel" && (in.Action == "approve-import") != (p.batch != nil) {
			return out, errStale
		}
		if in.Action != "cancel" && (in.Action == "revoke") != (p.revoke != "") {
			return out, errStale
		}
		draft, id, batch := p.draft, p.revoke, p.batch
		p.batch = nil
		p.draft, p.ticket, p.revoke = inventory.Registration{}, "", ""
		var err error
		switch in.Action {
		case "approve-import":
			err = s.ApproveBatch(batch)
		case "approve":
			err = s.Approve(draft)
		case "revoke":
			err = s.Revoke(id)
		case "cancel":
			if id == "" && batch == nil {
				err = s.Cancel(draft)
			}
		}
		if err != nil {
			return out, err
		}
	default:
		return out, inventory.ErrInvalidRecord
	}
	records, err := s.List()
	if err != nil {
		return out, err
	}
	out.Records = records
	out.Assets, err = s.Assets()
	if err != nil {
		return out, err
	}
	out.OT, err = s.Equipment()
	if err != nil {
		return out, err
	}
	out.History, err = s.History()
	if err == nil && in.Action == "export" {
		revoked := make(map[string]bool)
		for _, e := range out.History {
			if e.Action == "Revoked" {
				revoked[e.ID] = true
			}
		}
		rows := make([]fileRow, 0, len(records))
		for _, r := range records {
			if !revoked[r.ID] {
				rows = append(rows, fileRow{ID: r.ID, Label: r.Label, Asset: out.Assets[r.ID], OT: out.OT[r.ID]})
			}
		}
		out.File, err = encodeFile(in.Format, rows)
	}
	return out, err
}

func handler(host string, accounts map[string]*workspace, image []byte) http.Handler {
	return dashboardHandler(host, accounts, image, nil)
}

func dashboardHandler(host string, accounts map[string]*workspace, image []byte, login *localLogin) http.Handler {
	html := page
	if login != nil {
		html = strings.Replace(page, "<body>", `<body data-login="saved">`, 1)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != host {
			http.Error(w, "Invalid host", 403)
			return
		}
		switch {
		case (r.Method == "GET" || r.Method == "HEAD") && r.URL.Path == "/healthz":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			if r.Method == "GET" {
				io.WriteString(w, "ok\n")
			}
			return
		case r.Method == "GET" && r.URL.Path == "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, html)
			return
		case r.Method == "GET" && r.URL.Path == "/logo.webp":
			w.Header().Set("Content-Type", "image/webp")
			w.Write(image)
			return
		case r.Method != "POST":
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Origin") != "http://"+host || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Use the local dashboard.", 403)
			return
		}
		token := r.Header.Get("X-Demo-Key")
		if login != nil {
			switch r.URL.Path {
			case "/login":
				login.loginHTTP(w, r)
				return
			case "/logout":
				login.lookup(token, true)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		importing := r.URL.Path == "/inventory/import"
		if r.URL.Path != "/inventory" && !importing {
			http.NotFound(w, r)
			return
		}
		var p *workspace
		if login != nil {
			p = login.lookup(token, false)
			if p == nil {
				http.Error(w, "Sign in with your Castline key.", http.StatusUnauthorized)
				return
			}
		} else {
			p = accounts[token]
		}
		if p == nil {
			http.Error(w, "Open a complete account link from your terminal.", 401)
			return
		}
		var in input
		limit := int64(2048)
		if importing {
			limit = 2 << 20
		}
		body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		var tooLarge *http.MaxBytesError
		if errors.As(readErr, &tooLarge) {
			http.Error(w, "Request too large. Reduce the file or record size.", http.StatusRequestEntityTooLarge)
			return
		}
		if readErr != nil {
			http.Error(w, "Could not read request.", http.StatusBadRequest)
			return
		}
		dec := json.NewDecoder(strings.NewReader(string(body)))
		dec.DisallowUnknownFields()
		if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
			http.Error(w, "Invalid request.", 400)
			return
		}
		if importing && in.Action != "review-import" {
			http.Error(w, "Expected an import preview.", 400)
			return
		}
		var invalidFile *fileError
		out, err := p.handle(in)
		switch {
		case errors.Is(err, inventory.ErrAccess):
			if login != nil {
				login.lookup(token, true)
				http.Error(w, "Session expired. Sign in again.", 401)
			} else {
				http.Error(w, "Session expired. Restart the dashboard and use a fresh link.", 401)
			}
		case errors.As(err, &invalidFile):
			http.Error(w, invalidFile.Error(), 400)
		case errors.Is(err, sql.ErrNoRows):
			http.Error(w, "Record not found in this account.", 404)
		case errors.Is(err, inventory.ErrRevoked):
			http.Error(w, "This registration was already revoked.", 409)
		case errors.Is(err, inventory.ErrDuplicate):
			http.Error(w, "That ID is already in use. Choose another ID.", 409)
		case errors.Is(err, errStale):
			http.Error(w, "Preview expired. Review the item again.", 409)
		case errors.Is(err, inventory.ErrStaleEdit):
			http.Error(w, inventory.ErrStaleEdit.Error(), 409)
		case errors.Is(err, inventory.ErrUnchanged):
			http.Error(w, inventory.ErrUnchanged.Error(), 400)
		case errors.Is(err, inventory.ErrAsset):
			http.Error(w, inventory.ErrAsset.Error(), 400)
		case errors.Is(err, inventory.ErrOT):
			http.Error(w, inventory.ErrOT.Error(), 400)
		case errors.Is(err, inventory.ErrInvalidRecord):
			http.Error(w, "Use a two-digit ID and a short, nonempty label.", 400)
		case err != nil:
			http.Error(w, "Could not load inventory. Refresh before retrying.", 500)
		default:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(out)
		}
	})
}

func listenLocal(port int) (net.Listener, error) {
	if port < 0 || port > 65535 {
		return nil, errors.New("port must be between 0 and 65535 (0 selects a free port)")
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, fmt.Errorf("cannot open local port %d, choose another -port or use -port 0: %w", port, err)
	}
	return ln, nil
}

func run(dir string, reset bool, port int) error {
	var ln net.Listener
	var host string
	if !reset {
		listener, err := listenLocal(port)
		if err != nil {
			return err
		}
		ln = listener
		defer ln.Close()
		host = ln.Addr().String()
	}
	image, err := base64.StdEncoding.DecodeString(logo)
	if err != nil {
		return err
	}
	saved := dir != ""
	open := inventory.OpenSavedDemo
	if !saved {
		dir, err = os.MkdirTemp("", "inventory-dashboard-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		open = inventory.OpenDemo
	}
	a, err := inventory.NewDemoKey()
	if err != nil {
		return err
	}
	b, err := inventory.NewDemoKey()
	if err != nil {
		return err
	}
	d, err := open(dir, a, b)
	if err != nil {
		return err
	}
	defer d.Close()
	accounts := make(map[string]*workspace)
	var login *localLogin
	fmt.Println("Castline Inventory", version)
	if saved {
		hashes, err := loadLogin(dir, reset, os.Stdout)
		if err != nil {
			return err
		}
		if reset {
			return nil
		}
		login = &localLogin{demo: d, keys: [2]inventory.DemoKey{a, b}, hashes: hashes, sessions: accounts}
		fmt.Println("Local sign-in. Sessions last 15 minutes. Ctrl+C stops the dashboard and keeps your records.")
		fmt.Printf("Dashboard: http://%s/\n", host)
	} else {
		fmt.Println("Private links expire in 15 minutes. Ctrl+C stops the dashboard and removes temporary records.")
		for n, key := range []inventory.DemoKey{a, b} {
			s, err := d.SignIn(key)
			if err != nil {
				return err
			}
			token, err := inventory.NewDemoKey()
			if err != nil {
				return err
			}
			id := hex.EncodeToString(token[:])
			accounts[id] = &workspace{name: names[n], session: s}
			fmt.Printf("%s: http://%s/#%s\n", names[n], host, id)
		}
	}
	server := &http.Server{Handler: dashboardHandler(host, accounts, image, login), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	if err := server.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	port := flag.Int("port", 0, "localhost port (0 selects a free port)")
	dir := flag.String("data-dir", "", "private local folder for Cedar and Birch (omit for temporary mode)")
	reset := flag.Bool("reset-keys", false, "replace both saved inventory login keys and exit")
	flag.Parse()
	if flag.NArg() != 0 || (*reset && *dir == "") {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*dir, *reset, *port); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
