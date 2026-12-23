package recon

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"anchor.example.com/anchor/internal/netinfo"
)

func lines(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<16), 1<<20)
	for s.Scan() {
		out = append(out, s.Text())
	}
	return out
}

func identity() []Asset {
	var out []Asset
	host, _ := os.Hostname()
	add(&out, "host", host, "foothold hostname")
	if b, err := os.ReadFile("/proc/self/status"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if k, v, ok := strings.Cut(l, ":"); ok && (k == "Uid" || k == "Gid" || k == "CapEff") {
				add(&out, "service", k+"="+strings.TrimSpace(v), "process context")
			}
		}
	}
	if b, err := os.ReadFile("/proc/1/cgroup"); err == nil {
		for _, m := range []string{"docker", "kubepods", "lxc", "podman"} {
			if strings.Contains(string(b), m) {
				add(&out, "service", "container:"+m, "/proc/1/cgroup")
			}
		}
	}
	return out
}

func routes() []Asset {
	var out []Asset
	for _, l := range lines("/proc/net/route")[1:] {
		r, ok := netinfo.ParseRoute(l)
		if !ok || r.Default {
			continue
		}
		if ones, _ := r.Mask.Size(); ones > 0 && ones < 32 {
			add(&out, "cidr", r.Dest.Mask(r.Mask).String()+"/"+strconv.Itoa(ones), "route on "+r.Iface)
		}
	}
	for _, l := range lines("/proc/net/ipv6_route") {
		r, ok := netinfo.ParseRoute6(l)
		if !ok || r.Default {
			continue
		}
		if ones, _ := r.Mask.Size(); ones > 0 && ones < 128 {
			add(&out, "cidr", r.Dest.String()+"/"+strconv.Itoa(ones), "route6 on "+r.Iface)
		}
	}
	return out
}

func neighbors() []Asset {
	var out []Asset
	for _, l := range lines("/proc/net/arp")[1:] {
		if n, ok := netinfo.ParseARP(l); ok {
			add(&out, "ip", n.IP.String(), "arp "+n.Iface+" "+n.MAC)
		}
	}
	for _, l := range lines("/proc/net/ndisc_cache")[1:] {
		if n, ok := netinfo.ParseNDP(l); ok {
			add(&out, "ip", n.IP.String(), "ndp "+n.Iface)
		}
	}
	return out
}

func listeners() []Asset {
	var out []Asset
	for _, src := range []string{"/proc/net/tcp", "/proc/net/tcp6", "/proc/net/udp", "/proc/net/udp6"} {
		proto := strings.TrimPrefix(src, "/proc/net/")
		for _, l := range lines(src)[1:] {
			if s, ok := netinfo.ParseListen(l, proto); ok {
				add(&out, "service", proto+"://"+net.JoinHostPort(s.IP.String(), strconv.Itoa(s.Port)), "listening on foothold")
			}
		}
	}
	return out
}

func mounts() []Asset {
	var out []Asset
	for _, l := range lines("/proc/mounts") {
		f := strings.Fields(l)
		if len(f) < 3 {
			continue
		}
		switch f[2] {
		case "nfs", "nfs4", "cifs", "smb3", "fuse.sshfs", "9p":
			add(&out, "share", f[0], f[2]+" at "+f[1])
		}
	}
	return out
}

func resolv() []Asset {
	var out []Asset
	for _, l := range lines("/etc/resolv.conf") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "search", "domain":
			for _, d := range f[1:] {
				add(&out, "domain", strings.TrimSuffix(d, "."), "resolv "+f[0])
			}
		case "nameserver":
			add(&out, "ip", f[1], "dns")
		}
	}
	return out
}

func creds() []Asset {
	var out []Asset
	home, _ := os.UserHomeDir()
	for _, p := range []string{
		".ssh/id_rsa", ".ssh/id_ed25519", ".ssh/config", ".ssh/known_hosts",
		".aws/credentials", ".config/gcloud/credentials.db", ".azure/accessTokens.json",
		".docker/config.json", ".netrc", ".git-credentials", ".kube/config", ".pgpass",
	} {
		if st, err := os.Stat(filepath.Join(home, p)); err == nil && st.Mode().IsRegular() {
			add(&out, "credfile", filepath.Join(home, p), strconv.FormatInt(st.Size(), 10)+" bytes")
		}
	}
	return out
}

var edrNames = []string{"falcon", "csagent", "crowdstrike", "sentinelagent", "mdssd", "mcafee",
	"osqueryd", "wazuh", "elastic-agent", "auditbeat", "tanium", "cylance", "carbonblack",
	"qualys", "rapid7", "nessus", "saposcol"}

func edr() []Asset {
	var out []Asset
	dirs, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, d := range dirs {
		b, err := os.ReadFile(d)
		if err != nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(string(b)))
		for _, pat := range edrNames {
			if strings.Contains(name, pat) {
				add(&out, "service", name, "agent pid "+filepath.Base(filepath.Dir(d)))
				break
			}
		}
	}
	return out
}
