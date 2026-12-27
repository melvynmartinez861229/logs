// Comando basic: ejemplo de uso del paquete logs.
package main

import (
	"os"

	"github.com/melvynmartinez861229/logs"
)

func main() {
	log := logs.New(os.Stdout, logs.LevelDebug)

	log.Debugf("iniciando")
	log.Infof("hola desde el paquete logs")
	log.Warnf("esto es una advertencia")
	log.Errorf("esto es un error")
}
