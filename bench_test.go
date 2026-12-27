package logs_test

import (
	"io"
	"strings"
	"testing"

	"github.com/melvynmartinez861229/logs"
)

func BenchmarkEscrito(b *testing.B) {
	log := logs.New(io.Discard, logs.LevelInfo)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		log.Infof("peticion %d de %s", 1234, "cliente")
	}
}

func BenchmarkSinArgumentos(b *testing.B) {
	log := logs.New(io.Discard, logs.LevelInfo)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		log.Infof("servidor escuchando")
	}
}

func BenchmarkMensajeLargo(b *testing.B) {
	log := logs.New(io.Discard, logs.LevelInfo)
	msg := strings.Repeat("x", 2048)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		log.Infof("%s", msg)
	}
}

func BenchmarkEscritoParalelo(b *testing.B) {
	log := logs.New(io.Discard, logs.LevelInfo)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			log.Infof("peticion %d de %s", 1234, "cliente")
		}
	})
}

func BenchmarkFiltrado(b *testing.B) {
	log := logs.New(io.Discard, logs.LevelInfo)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		log.Debugf("peticion %d de %s", 1234, "cliente")
	}
}

func BenchmarkFiltradoParalelo(b *testing.B) {
	log := logs.New(io.Discard, logs.LevelInfo)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			log.Debugf("x")
		}
	})
}

func BenchmarkLast(b *testing.B) {
	log := logs.New(io.Discard, logs.LevelInfo)
	for i := 0; i < logs.StoreCapacity; i++ {
		log.Infof("peticion %d de %s", i, "cliente")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = log.Store().Last(logs.LevelInfo)
	}
}

// sink obliga a que el Logger se reserve en el heap al medir New.
var sink *logs.Logger

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = logs.New(io.Discard, logs.LevelInfo)
	}
}
