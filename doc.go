// Package logs provee un logger pequeño y sin dependencias, con niveles.
//
// Un Logger escribe entradas con fecha y hora en un io.Writer y las filtra
// según un nivel mínimo:
//
//	log := logs.New(os.Stdout, logs.LevelInfo)
//	log.Infof("escuchando en %s", addr)
//
// Además guarda en un Store las últimas StoreCapacity (256) entradas de cada
// nivel, accesibles con log.Store().Last(level) o con un Store independiente:
//
//	s := logs.NewStore()
//	s.Add(logs.Entry{Level: logs.LevelWarn, Message: "cuidado"})
//	ultimos := s.Last(logs.LevelWarn)
package logs
