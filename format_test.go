package logs_test

import (
	"bytes"
	"io"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/melvynmartinez861229/logs"
)

func TestFormatoDeLinea(t *testing.T) {
	var buf bytes.Buffer
	log := logs.New(&buf, logs.LevelDebug)

	log.Debugf("a")
	log.Infof("b %d", 1)
	log.Warnf("c")
	log.Errorf("d")

	const ts = `\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(Z|[+-]\d\d:\d\d)`
	want := regexp.MustCompile("^" +
		ts + " DEBUG a\n" +
		ts + " INFO  b 1\n" +
		ts + " WARN  c\n" +
		ts + " ERROR d\n$")
	if !want.Match(buf.Bytes()) {
		t.Fatalf("formato inesperado:\n%q", buf.String())
	}
}

func TestUsoConcurrente(t *testing.T) {
	log := logs.New(io.Discard, logs.LevelDebug)

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				log.Infof("goroutine %d entrada %d", g, i)
				log.Errorf("goroutine %d entrada %d", g, i)
				if i%50 == 0 {
					log.SetLevel(logs.Level(g % 2))
					log.Store().Last(logs.LevelInfo)
					log.Store().Count(logs.LevelError)
				}
			}
		}(g)
	}
	wg.Wait()

	if got := log.Store().Count(logs.LevelError); got != logs.StoreCapacity {
		t.Errorf("Count(error) = %d, se esperaba %d", got, logs.StoreCapacity)
	}
}

func TestSaltosDeLinea(t *testing.T) {
	for _, tt := range []struct {
		nombre, msg, escrito string
	}{
		{"interior", "a\nERROR falso", `a\nERROR falso`},
		{"retorno", "a\rb", `a\rb`},
		{"final", "a\n", "a"},
		{"final CRLF", "a\r\n", "a"},
		{"doble final", "a\n\n", `a\n`},
		{"solo salto", "\n", ""},
		{"largo", strings.Repeat("y", 1000) + "\nz", strings.Repeat("y", 1000) + `\nz`},
	} {
		var buf bytes.Buffer
		log := logs.New(&buf, logs.LevelInfo)
		log.Infof("%s", tt.msg)

		_, got, ok := strings.Cut(buf.String(), " INFO  ")
		if !ok || got != tt.escrito+"\n" {
			t.Errorf("%s: se escribió %q", tt.nombre, buf.String())
		}
		if last := log.Store().Last(logs.LevelInfo); len(last) != 1 || last[0].Message != tt.msg {
			t.Errorf("%s: el store no guardó el mensaje original: %q", tt.nombre, last)
		}
	}
}
