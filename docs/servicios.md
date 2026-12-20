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
