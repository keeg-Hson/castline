package scope

import "time"

type Grant struct {
	Resource string
	Expires  time.Time
}

func (g Grant) Allows(resource string, now time.Time) bool {
	return resource != "" && g.Resource == resource && now.Before(g.Expires)
}
