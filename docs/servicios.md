# Registro de actividad y configuración

## Configuración

Se configuran dos cosas: de dónde se leen las páginas del ranking de cada temporada (#48), que es obligatoria, y el nivel mínimo a partir del cual se escriben los registros, que si no se indica es información.

Los valores se guardan en un servidor de configuración, así se pueden cambiar sin tocar el código. La dirección de ese servidor se lee de una variable de entorno, porque hay que saberla antes de poder preguntarle nada.

### Requisitos

Busco un servidor que guarde pares clave-valor y se consulte por red, porque lo que se configura son valores sueltos con un nombre y la aplicación puede estar en otra máquina. Entre los que hacen eso, elijo uno que cumpla estos dos requisitos:

1. **Tiene una licencia aprobada por la OSI** (https://opensource.org/licenses). El proyecto es software libre y quien lo use tiene que poder montar también el servidor sin restricciones.
2. **Tiene un cliente para Go que ha publicado alguna versión en el último año,** según pkg.go.dev (https://pkg.go.dev). Go saca dos versiones al año y solo mantiene las dos últimas, así que un cliente más antiguo se publicó antes que todas las que tienen soporte.

### Opciones

Miro los tres servidores que nombra el temario (https://github.com/JJ/IV/blob/master/documentos/temas/Microservicios.md). Los tres guardan pares clave-valor y se consultan por red.

- **Consul** (https://github.com/hashicorp/consul) no cumple el 1: desde la versión 1.17 usa la Business Source License, que no está aprobada por la OSI.
- **ZooKeeper** (https://github.com/apache/zookeeper) no cumple el 2: su repositorio solo trae clientes para Java y C, y el de Go que he encontrado (https://pkg.go.dev/github.com/go-zookeeper/zk) publicó su última versión en julio de 2024.
- **etcd** (https://github.com/etcd-io/etcd) cumple los dos: usa la licencia Apache 2.0 y su cliente para Go (https://pkg.go.dev/go.etcd.io/etcd/client/v3) publicó la última en diciembre de 2026.

### Decisión final

Uso etcd, que es el único que cumple los dos requisitos.

### Cómo llega a la aplicación

La configuración se lee en un objeto que se inyecta a quien la necesita. Ese objeto pregunta a etcd y, si no responde o no tiene el valor, usa la variable de entorno y deja un aviso en los registros. Si tampoco está ahí, da un error cuando el valor es obligatorio y usa el valor por defecto cuando es opcional.

## Registro de actividad

La aplicación deja registro de lo que hace al construir el histórico, sobre todo de lo que sale mal (#49).

**Requisito:** la biblioteca tiene niveles y deja elegir el mínimo que se escribe, porque ese nivel es una de las cosas que se configuran.

**Criterio:** el tiempo que tarda en cargarse el histórico con los registros puestos, cuanto menos mejor. Como ese tiempo cambia de una vez a otra, comparo la media más y menos la desviación típica de cada una. Si dos se solapan, las considero igual de rápidas y elijo la que no añada otra dependencia que mantener.

**Opciones:** las dos que trae Go, `log` (https://pkg.go.dev/log) y `log/slog` (https://pkg.go.dev/log/slog), y tres externas, cada una usada por más de 18.000 paquetes según pkg.go.dev: zap (https://pkg.go.dev/go.uber.org/zap), zerolog (https://pkg.go.dev/github.com/rs/zerolog) y logrus (https://pkg.go.dev/github.com/sirupsen/logrus). `log` no cumple el requisito porque no tiene niveles.

**Medidas:** 20 repeticiones de `go test -bench` para cada una, cargando las páginas del ranking de 2024, 2025 y 2026:

- `log/slog`: 997 ± 43 µs
- zap: 997 ± 61 µs
- zerolog: 1000 ± 41 µs
- logrus: 1056 ± 51 µs

![Medida de las bibliotecas de registros](../imgs/registros.png)

**Decisión:** los intervalos de las cuatro se solapan, así que uso `log/slog`, que es la que trae Go y no añade otra dependencia.
