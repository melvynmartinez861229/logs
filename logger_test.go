package logs_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/melvynmartinez861229/logs"
)

func TestLoggerFiltersByLevel(t *testing.T) {
	var buf bytes.Buffer
	log := logs.New(&buf, logs.LevelWarn)

	log.Debugf("mensaje de debug")
	log.Infof("mensaje de info")
	log.Warnf("mensaje de warn")
	log.Errorf("mensaje de error")

	got := buf.String()
	if strings.Contains(got, "mensaje de debug") || strings.Contains(got, "mensaje de info") {
		t.Fatalf("se escribieron entradas por debajo del nivel:\n%s", got)
	}
	if !strings.Contains(got, "mensaje de warn") || !strings.Contains(got, "mensaje de error") {
		t.Fatalf("se esperaban las entradas de warn y error:\n%s", got)
	}
}

func TestLoggerNilDiscards(t *testing.T) {
	var log *logs.Logger
	log.Infof("no debe fallar")
	if log.Enabled(logs.LevelError) {
		t.Fatal("un logger nil no debe estar habilitado")
	}
	if log.Store() != nil {
		t.Fatal("Store() de un logger nil debe ser nil")
	}
}

func TestLoggerGuardaEnStore(t *testing.T) {
	var buf bytes.Buffer
	log := logs.New(&buf, logs.LevelInfo)

	log.Debugf("filtrado")
	log.Warnf("algo %s", "raro")

	s := log.Store()
	if s == nil {
		t.Fatal("Store() devolvió nil")
	}
	last := s.Last(logs.LevelWarn)
	if len(last) != 1 {
		t.Fatalf("Last(warn) tiene %d entradas, se esperaba 1", len(last))
	}
	if last[0].Message != "algo raro" || last[0].Level != logs.LevelWarn || last[0].Time.IsZero() {
		t.Errorf("entrada guardada = %+v", last[0])
	}
	if got := s.Count(logs.LevelDebug); got != 0 {
		t.Errorf("Count(debug) = %d, se esperaba 0 (filtrado)", got)
	}
}

func TestParseLevel(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want logs.Level
	}{
		{"debug", logs.LevelDebug},
		{"INFO", logs.LevelInfo},
		{"warn", logs.LevelWarn},
		{"ERROR", logs.LevelError},
		{"Info", logs.LevelInfo},
		{"wArN", logs.LevelWarn},
	} {
		got, err := logs.ParseLevel(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("ParseLevel(%q) = %v, %v; se esperaba %v, nil", tt.in, got, err, tt.want)
		}
	}
	if _, err := logs.ParseLevel("fatal"); err == nil {
		t.Error("se esperaba un error para un nivel desconocido")
	}
}
