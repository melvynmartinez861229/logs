package logs

import (
	"strings"
	"sync"
	"time"
)

// StoreCapacity es el máximo de entradas que se guarda por cada nivel.
const StoreCapacity = 256

// Entry es una entrada de log almacenada.
type Entry struct {
	Time    time.Time
	Level   Level
	Message string
}

// maxRetainedMessage es la capacidad máxima que una posición reutiliza. Una
// mayor se libera al sobrescribirse, para no retener memoria tras un mensaje
// enorme.
const maxRetainedMessage = 4 << 10

// slot es una posición del buffer circular. El mensaje se copia en un []byte
// que se reutiliza en cada vuelta.
type slot struct {
	time time.Time
	msg  []byte
}

// ring es un buffer circular de tamaño fijo para un solo nivel. Al llenarse,
// la escritura siguiente sobrescribe la entrada más vieja en O(1).
type ring struct {
	slots [StoreCapacity]slot
	next  int
	count int
}

// advance reserva la siguiente posición y devuelve su slot, con el mensaje
// vacío y listo para copiar en él.
func (r *ring) advance(t time.Time) *slot {
	s := &r.slots[r.next]
	r.next = (r.next + 1) % StoreCapacity
	if r.count < StoreCapacity {
		r.count++
	}
	if cap(s.msg) > maxRetainedMessage {
		s.msg = nil
	}
	s.time = t
	s.msg = s.msg[:0]
	return s
}

// snapshot devuelve una copia de las entradas de la más vieja a la más nueva.
// Todos los mensajes comparten una única reserva de memoria.
func (r *ring) snapshot(level Level) []Entry {
	start := (r.next - r.count + StoreCapacity) % StoreCapacity

	size := 0
	for i := 0; i < r.count; i++ {
		size += len(r.slots[(start+i)%StoreCapacity].msg)
	}
	var all strings.Builder
	all.Grow(size)
	for i := 0; i < r.count; i++ {
		all.Write(r.slots[(start+i)%StoreCapacity].msg)
	}

	text := all.String()
	out := make([]Entry, r.count)
	for i := range out {
		s := &r.slots[(start+i)%StoreCapacity]
		out[i] = Entry{Time: s.time, Level: level, Message: text[:len(s.msg)]}
		text = text[len(s.msg):]
	}
	return out
}

const levelCount = int(LevelError) + 1

// Store guarda las últimas StoreCapacity entradas de cada nivel, de forma
// independiente. Es seguro para uso concurrente y un *Store nil se ignora.
type Store struct {
	mu    sync.RWMutex
	rings [levelCount]*ring // cada uno se crea con su primera entrada
}

// NewStore devuelve un Store vacío.
func NewStore() *Store {
	return &Store{}
}

// Add guarda una entrada en el buffer de su nivel. Los niveles desconocidos
// se ignoran.
func (s *Store) Add(e Entry) {
	if s == nil || !validLevel(e.Level) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sl := s.ring(e.Level).advance(e.Time)
	sl.msg = append(sl.msg, e.Message...)
}

// addBytes es como Add, pero copia el mensaje desde un []byte sin convertirlo
// a string.
func (s *Store) addBytes(t time.Time, level Level, msg []byte) {
	if s == nil || !validLevel(level) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sl := s.ring(level).advance(t)
	sl.msg = append(sl.msg, msg...)
}

// ring devuelve el buffer de un nivel y lo crea si hace falta. Requiere s.mu
// bloqueado para escritura.
func (s *Store) ring(level Level) *ring {
	r := s.rings[level]
	if r == nil {
		r = new(ring)
		s.rings[level] = r
	}
	return r
}

// Last devuelve las últimas entradas guardadas de un nivel, de la más vieja a
// la más nueva. Devuelve nil si no hay entradas o el nivel es desconocido.
func (s *Store) Last(level Level) []Entry {
	if s == nil || !validLevel(level) {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if r := s.rings[level]; r != nil {
		return r.snapshot(level)
	}
	return nil
}

// Count devuelve cuántas entradas hay guardadas de un nivel (máximo
// StoreCapacity).
func (s *Store) Count(level Level) int {
	if s == nil || !validLevel(level) {
		return 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if r := s.rings[level]; r != nil {
		return r.count
	}
	return 0
}

func validLevel(l Level) bool {
	return l >= 0 && int(l) < levelCount
}
