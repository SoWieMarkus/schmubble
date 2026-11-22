package language_test

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

var benchmarkWords = []string{"HAUS", "HAUSTÜR", "STRASSENBAHN", "QXZ", "ÄRGERN", "ZUSAMMENFASSUNG", "AB", "BAUM"}

func germanDictionary(b *testing.B) *language.DAWG {
	b.Helper()
	lang, err := languages.GetLanguage(language.DE)
	if err != nil {
		b.Fatal(err)
	}
	return lang.Dictionary
}

func BenchmarkDAWG_HasWord(b *testing.B) {
	d := germanDictionary(b)
	for i := 0; b.Loop(); i++ {
		d.HasWord(benchmarkWords[i%len(benchmarkWords)])
	}
}

func BenchmarkDAWG_HasPrefix(b *testing.B) {
	d := germanDictionary(b)
	for i := 0; b.Loop(); i++ {
		d.HasPrefix(benchmarkWords[i%len(benchmarkWords)])
	}
}
