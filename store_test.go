package logs_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/melvynmartinez861229/logs"
)

func TestStoreConservaUltimas256PorNivel(t *testing.T) {
	s := logs.NewStore()
	for i := 0; i < 300; i++ {
		s.Add(logs.Entry{Level: logs.LevelWarn, Message: fmt.Sprintf("warn %d", i)})
	}

	if got := s.Count(logs.LevelWarn); got != logs.StoreCapacity {
		t.Fatalf("Count = %d, se esperaba %d", got, logs.StoreCapacity)
	}

	last := s.Last(logs.LevelWarn)
	if len(last) != logs.StoreCapacity {
		t.Fatalf("len(Last) = %d, se esperaba %d", len(last), logs.StoreCapacity)
	}
	for i, e := range last {
		want := fmt.Sprintf("warn %d", 44+i)
		if e.Message != want {
			t.Fatalf("posición %d = %q, se esperaba %q", i, e.Message, want)
		}
	}
}

func TestStoreNivelesIndependientes(t *testing.T) {
	s := logs.NewStore()
	for i := 0; i < 10; i++ {
		s.Add(logs.Entry{Level: logs.LevelWarn, Message: "warn"})
	}
	for i := 0; i < 3; i++ {
		s.Add(logs.Entry{Level: logs.LevelError, Message: "error"})
	}

	if got := s.Count(logs.LevelWarn); got != 10 {
		t.Errorf("Count(warn) = %d, se esperaba 10", got)
	}
	if got := s.Count(logs.LevelError); got != 3 {
		t.Errorf("Count(error) = %d, se esperaba 3", got)
	}
	if got := s.Count(logs.LevelInfo); got != 0 {
		t.Errorf("Count(info) = %d, se esperaba 0", got)
	}
	if last := s.Last(logs.LevelInfo); last != nil {
		t.Errorf("Last(info) = %v, se esperaba nil", last)
	}
}

func TestStoreNivelDesconocido(t *testing.T) {
	s := logs.NewStore()
	s.Add(logs.Entry{Level: logs.Level(99), Message: "x"})
	if got := s.Count(logs.Level(99)); got != 0 {
		t.Errorf("Count(99) = %d, se esperaba 0", got)
	}
	if got := s.Last(logs.Level(99)); got != nil {
		t.Errorf("Last(99) = %v, se esperaba nil", got)
	}
}

func TestStoreNil(t *testing.T) {
	var s *logs.Store
	s.Add(logs.Entry{Level: logs.LevelInfo, Message: "x"})
	if s.Count(logs.LevelInfo) != 0 || s.Last(logs.LevelInfo) != nil {
		t.Error("un Store nil debe ignorar todo")
	}
}

// Los slots se reutilizan: lo devuelto por Last no debe cambiar después.
func TestStoreLastEsUnaCopia(t *testing.T) {
	s := logs.NewStore()
	largo := strings.Repeat("x", 10_000)
	s.Add(logs.Entry{Level: logs.LevelInfo, Message: largo})
	s.Add(logs.Entry{Level: logs.LevelInfo, Message: ""})
	s.Add(logs.Entry{Level: logs.LevelInfo, Message: "corto"})

	antes := s.Last(logs.LevelInfo)
	for i := 0; i < 2*logs.StoreCapacity; i++ {
		s.Add(logs.Entry{Level: logs.LevelInfo, Message: "otro"})
	}

	for i, want := range []string{largo, "", "corto"} {
		if antes[i].Message != want {
			t.Errorf("entrada %d cambió o es incorrecta (len %d)", i, len(antes[i].Message))
		}
	}
	for _, e := range s.Last(logs.LevelInfo) {
		if e.Message != "otro" || e.Level != logs.LevelInfo {
			t.Fatalf("entrada inesperada: %+v", e)
		}
	}
}
