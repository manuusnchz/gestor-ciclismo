package configuracion

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

const (
	direccionDeEtcd = "GESTOR_CICLISMO_ETCD"
	clavePaginas    = "GESTOR_CICLISMO_PAGINAS"
)

type Configuracion map[int]string

func NewConfiguracion(registro *slog.Logger) (Configuracion, error) {
	etcd, err := clientv3.New(clientv3.Config{Endpoints: []string{os.Getenv(direccionDeEtcd)}})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", direccionDeEtcd, err)
	}
	defer etcd.Close()

	var configuracion Configuracion

	paginas := leerPaginas(etcd, registro)
	if err := json.Unmarshal([]byte(paginas), &configuracion); err != nil {
		return nil, fmt.Errorf("%s: %w", clavePaginas, err)
	}

	return configuracion, nil
}

func leerPaginas(etcd clientv3.KV, registro *slog.Logger) string {
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()

	respuesta, err := etcd.Get(ctx, clavePaginas)
	if err == nil && len(respuesta.Kvs) > 0 {
		return string(respuesta.Kvs[0].Value)
	}

	registro.Warn("etcd no da las páginas, se usa la variable de entorno", "error", err)

	return os.Getenv(clavePaginas)
}
