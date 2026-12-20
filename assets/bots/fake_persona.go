package bots

import (
	"maps"
	"slices"
	"testing"
)

// UsePersona gives the bot with the given id the persona p for lang for the
// rest of the test. It is meant for tests of other packages: the embedded
// roster may have no personas. Use a language no other test relies on, as
// tests running in parallel see the persona too.
func UsePersona(t testing.TB, id, lang string, p Persona) {
	t.Helper()
	prev := active.Load()
	list := slices.Clone(prev.list)
	found := false
	for i, b := range list {
		if b.ID != id {
			continue
		}
		b.Personas = maps.Clone(b.Personas)
		if b.Personas == nil {
			b.Personas = map[string]Persona{}
		}
		b.Personas[lang] = p
		list[i] = b
		found = true
	}
	if !found {
		t.Fatalf("unknown bot %q", id)
	}
	active.Store(newRosterState(list))
	t.Cleanup(func() { active.Store(prev) })
}
