package fury

import "github.com/google/uuid"

type FuryTemplate func(master *uuid.UUID) *Fury

var Registry = map[string]FuryTemplate{
	"shiki_ika": NewShikiIka,
	"reimi":     NewReimi,
}

func NewFuryByID(id string, master *uuid.UUID) (*Fury, bool) {
	tmpl, ok := Registry[id]
	if !ok {
		return nil, false
	}
	return tmpl(master), true
}

func ListStarterIDs() []string {
	return []string{"shiki_ika", "reimi"}
}
