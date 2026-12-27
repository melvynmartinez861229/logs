package logs

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

// maxPooledBuffer es la capacidad máxima de un buffer que vuelve al pool. Los
// más grandes se descartan para no retener memoria tras un mensaje enorme.
const maxPooledBuffer = 64 << 10

// levelWidth es el ancho mínimo de la columna del nivel en cada línea.
const levelWidth = 5

// bufPool recicla los buffers donde se construyen las líneas.
var bufPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 256)
		return &b
	},
}

// Logger escribe entradas de log con niveles en un io.Writer y las guarda en
// un Store. Es seguro para uso concurrente y un *Logger nil descarta todas las
// entradas.
//
// Los saltos de línea de un mensaje se escriben como los textos \n y \r, para
// que cada entrada ocupe una sola línea; uno final se omite. El Store guarda el
// mensaje original.
//
// Cada entrada se entrega al io.Writer en una sola llamada a Write. Como exige
// io.Writer, el destino no debe conservar el slice que recibe.
type Logger struct {
	mu    sync.Mutex // serializa las escrituras en out y en store
	out   io.Writer
	level atomic.Int64
	store *Store
}

// New devuelve un Logger que escribe en out y descarta las entradas por
// debajo de level. Si out es nil, usa io.Discard.
func New(out io.Writer, level Level) *Logger {
	if out == nil {
		out = io.Discard
	}
	l := &Logger{out: out, store: NewStore()}
	l.level.Store(int64(level))
	return l
}

// Store devuelve el Store donde el Logger guarda las últimas StoreCapacity
// entradas de cada nivel. Devuelve nil si el Logger es nil.
func (l *Logger) Store() *Store {
	if l == nil {
		return nil
	}
	return l.store
}

// SetLevel cambia el nivel mínimo que se escribe.
func (l *Logger) SetLevel(level Level) {
	if l == nil {
		return
	}
	l.level.Store(int64(level))
}

// Enabled indica si se escribirían las entradas del nivel dado.
func (l *Logger) Enabled(level Level) bool {
	return l != nil && int64(level) >= l.level.Load()
}

// Debugf escribe un mensaje formateado con nivel LevelDebug.
func (l *Logger) Debugf(format string, args ...any) { l.log(LevelDebug, format, args...) }

// Infof escribe un mensaje formateado con nivel LevelInfo.
func (l *Logger) Infof(format string, args ...any) { l.log(LevelInfo, format, args...) }

// Warnf escribe un mensaje formateado con nivel LevelWarn.
func (l *Logger) Warnf(format string, args ...any) { l.log(LevelWarn, format, args...) }

// Errorf escribe un mensaje formateado con nivel LevelError.
func (l *Logger) Errorf(format string, args ...any) { l.log(LevelError, format, args...) }

func (l *Logger) log(level Level, format string, args ...any) {
	if !l.Enabled(level) {
		return
	}
	now := time.Now()

	// La línea se construye fuera del mutex, en un único buffer reciclado.
	bp := bufPool.Get().(*[]byte)
	b := now.AppendFormat((*bp)[:0], time.RFC3339)
	b = append(b, ' ')
	name := level.String()
	b = append(b, name...)
	for i := len(name); i < levelWidth; i++ {
		b = append(b, ' ')
	}
	b = append(b, ' ')
	start := len(b)
	b = fmt.Appendf(b, format, args...)
	end := len(b)

	msg := b[start:end]
	if bytes.IndexByte(msg, '\n') < 0 && bytes.IndexByte(msg, '\r') < 0 {
		// Caso habitual: la línea se completa en el mismo buffer.
		b = append(b, '\n')
		l.write(now, level, b, msg)
	} else {
		// La línea escapada va en otro buffer: el store guarda el original.
		ep := bufPool.Get().(*[]byte)
		e := appendEscaped(append((*ep)[:0], b[:start]...), trimNewline(msg))
		e = append(e, '\n')
		l.write(now, level, e, msg)
		putBuffer(ep, e)
	}
	putBuffer(bp, b)
}

// putBuffer devuelve al pool un buffer que no sea demasiado grande.
func putBuffer(bp *[]byte, b []byte) {
	if cap(b) <= maxPooledBuffer {
		*bp = b
		bufPool.Put(bp)
	}
}

// trimNewline quita un único salto de línea final, "\n" o "\r\n".
func trimNewline(msg []byte) []byte {
	if n := len(msg); n > 0 && msg[n-1] == '\n' {
		msg = msg[:n-1]
		if n > 1 && msg[n-2] == '\r' {
			msg = msg[:n-2]
		}
	}
	return msg
}

// appendEscaped agrega msg a dst escribiendo los saltos de línea como los
// textos \n y \r, para que cada entrada ocupe una sola línea.
func appendEscaped(dst, msg []byte) []byte {
	for _, c := range msg {
		switch c {
		case '\n':
			dst = append(dst, '\\', 'n')
		case '\r':
			dst = append(dst, '\\', 'r')
		default:
			dst = append(dst, c)
		}
	}
	return dst
}

// write envía la línea al destino y guarda el mensaje en el store.
func (l *Logger) write(now time.Time, level Level, line, msg []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.out.Write(line)
	l.store.addBytes(now, level, msg)
}
