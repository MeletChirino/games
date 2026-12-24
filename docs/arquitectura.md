# Arquitectura inicial

**Estado:** propuesta para el primer MVP; debe evolucionar con las decisiones de producto y la implementación.

## Objetivo y límites

La aplicación sustituye cartas o formularios de una actividad de fiesta: las personas responden desde sus teléfonos y reciben dinámicamente la información correspondiente a medida que avanza el juego. Las primeras versiones no tendrán una pantalla común ni una pantalla dedicada al anfitrión. Las dinámicas, conversaciones y demás interacciones siguen ocurriendo en persona; no se busca crear un juego multijugador en línea.

El diseño prioriza una instalación pequeña y portable en un homelab doméstico: un único servicio Go, una interfaz web en JavaScript y almacenamiento local. Cada juego será un módulo independiente que usa contratos compartidos del núcleo; los módulos no serán servicios desplegados por separado. No requiere cuentas, servicios externos ni un proceso Node.js en producción.

## Alcance de la prueba actual

El prototipo ejecutable de **Yo nunca nunca** es deliberadamente más acotado que esta arquitectura objetivo: un teléfono muestra y avanza un mazo compartido; el grupo responde y conversa en persona. No hay sesiones/salas digitales, registro de participantes, puntos ni rondas estructuradas. Las frases aprobadas y sus etiquetas `banned` viven en `games/yo-nunca-nunca/frases.json`; los envíos sin aprobar van a `frases-pendientes.json`; el prompt actual solo vive en memoria y vuelve a sortearse al reiniciar. El uso inmediato previsto es una prueba privada desde el homelab por Tailscale, para recoger feedback; no es una aprobación de producción ni un encargo para implementar las funciones diferidas.

## Suposiciones para una evolución posterior

Los flujos de fiesta y ronda siguientes describen una posible evolución; no son requisitos del prototipo actual de un solo teléfono.

- Una **fiesta** agrupa una o más **rondas**. El anfitrión crea la fiesta y comparte un código o enlace de acceso.
- Cada ronda tiene título, instrucciones y un formulario. Las personas envían sus respuestas desde el navegador; la aplicación no las muestra públicamente mientras se reciben.
- La información del juego se actualiza dinámicamente en los teléfonos de los participantes. Las respuestas se presentan como texto, nunca como HTML ejecutable. El rol de control/moderación depende de cada juego; cuando hace falta, se ejerce desde un teléfono, nunca desde una pantalla dedicada.
- Los participantes no necesitan cuentas. Puede usarse un alias visible; no se solicitan correo ni otros datos personales en el MVP.
- El servicio sirve la interfaz y la API desde el mismo origen. En la primera etapa se accede desde la red local o por la tailnet privada de Tailscale; la publicación por Internet pública queda pendiente.
- Cada juego es un módulo separado del resto: comparte solo las interfaces del núcleo para registro, estado, validación y persistencia; no importa ni modifica directamente otro juego.
- La aplicación solo coordina la recepción y presentación. No gestiona chat, voz, emparejamiento ni las acciones presenciales.

## Componentes

| Componente | Responsabilidad |
| --- | --- |
| Navegadores de participantes | Entrar a una fiesta, enviar respuestas y recibir actualizaciones del juego dinámicamente en cada teléfono. HTML, CSS y JavaScript nativo usando `fetch`. |
| Teléfono de control (según el juego) | Algunos juegos pueden requerir que una persona avance o modere desde una vista móvil; no habrá pantalla separada para anfitrión. |
| Núcleo Go | Servir archivos estáticos y API HTTP/JSON; administrar fiestas y contratos comunes; validar solicitudes y permisos. |
| Módulos de juego | Implementar de forma independiente las reglas, el estado, la validación y la interfaz específica de cada juego, mediante interfaces compartidas del núcleo. |
| SQLite local | Persistir estado común y datos de juegos en un archivo local, con transacciones y configuración para concurrencia de lecturas. |

En el prototipo actual todavía no hay SQLite: las frases publicadas y los reportes `banned` se guardan en `frases.json`, las propuestas en `frases-pendientes.json` y el sorteo actual es estado en memoria. La tabla describe el diseño futuro.
| Proxy inverso (futuro) | Terminar HTTPS y encaminar el tráfico externo al servicio. No forma parte de la primera etapa; ver la tarea en el README. |

```mermaid
flowchart LR
    P[Teléfonos de participantes] -->|LAN o Tailscale privado| G[Servicio Go con módulos de juego]
    C[Teléfono de control, si hace falta] -.->|LAN o Tailscale privado| G
    G <--> D[(SQLite local)]
    I[Clientes por Internet] -. etapa futura .-> R[Proxy inverso HTTPS]
    R -.-> G
```

El proceso Go sirve tanto la interfaz como los endpoints, evitando CORS y reduciendo piezas de despliegue. Se elige un **monolito modular**: cada juego es un paquete/módulo Go independiente registrado en el núcleo, con sus recursos JavaScript y su lógica separados; todos se compilan juntos en un único ejecutable. No se usarán plugins dinámicos ni microservicios para el MVP. La meta es distribuir un solo ejecutable con los recursos web incluidos; se preferirá un controlador SQLite que no requiera CGO para mantener builds sencillos entre plataformas.

## Flujos principales de una evolución posterior

1. Una persona organizadora crea una fiesta y recibe un código de acceso. Si ese juego tiene un rol de control, recibe también una credencial separada del código compartible.
2. La ronda se inicia con instrucciones y un formulario definidos por el juego. La persona organizadora comparte el enlace/código en persona (por ejemplo, mediante QR).
3. Los participantes abren la página desde sus teléfonos y envían respuestas. El servidor valida y guarda cada envío; las acciones de control solo están disponibles si se define ese rol.
4. La actividad avanza y el servidor determina qué información corresponde mostrar; cada teléfono participante consulta el estado actual y actualiza su vista sin recargar manualmente. Como primera opción, se propone polling HTTP mientras la ronda está activa, pausado cuando la pestaña está en segundo plano.
5. El control y la moderación se definen por juego: si la actividad necesita una persona que avance o modere, lo hará desde un teléfono; si no, el propio juego define cómo avanzar.
6. El anfitrión/organizador elimina la fiesta al terminar. La política de expiración automática queda por definir antes de exponer el servicio públicamente.

## Diseño lógico de datos

- **Fiesta:** identificador interno aleatorio, código de entrada, estado y fechas de creación/cierre; credencial de control opcional, almacenada como hash si el flujo la requiere.
- **Ronda:** fiesta asociada, título, instrucciones, definición/versionado del formulario y estado (`borrador`, `recibiendo`, `cerrada`, `revelada`).
- **Módulo de juego:** identificador estable y versión; implementa sus tipos de ronda, reglas, validadores y vistas sin acoplarse a otros módulos.
- **Respuesta/estado de juego:** ronda asociada, alias opcional, contenido estructurado validado por el servidor, fechas de envío y estado específico definido por el módulo.

SQLite es la fuente de verdad. Los datos no dependen de la memoria del proceso y sobreviven reinicios. El núcleo administra tablas comunes; cada juego guarda su estado en tablas con nombres/versiones propios o en un payload estructurado versionado, sin abrir una base independiente por módulo. El MVP debe ofrecer una acción autorizada para borrar la fiesta completa. Los límites de tamaño y cantidad de envíos deben validarse en el servidor; las restricciones concretas se fijarán al implementar los formularios.

### Concurrencia y elección de SQLite

SQLite es la opción inicial por ser embebida, liviana y operar en un único archivo sin un servidor de base de datos separado. En modo WAL permite que varias lecturas ocurran concurrentemente con una escritura; **las escrituras siguen serializadas, con un solo escritor a la vez**. Esto encaja como punto de partida para grupos domésticos si las transacciones son breves, pero no equivale a escrituras ilimitadas en paralelo.

La implementación deberá configurar WAL y un `busy_timeout` acotado por conexión, mantener transacciones cortas y limitar el pool de conexiones de Go para el patrón de uso real. La espera ante contención evita fallos inmediatos, pero no elimina el límite de un escritor. El objetivo inicial son reuniones domésticas; todavía no hay una cifra máxima de participantes ni un patrón medido de escrituras simultáneas. Antes de aumentar la escala se medirá con envíos y consultas concurrentes representativos; si hay contención sostenida de escritura o se necesitan varias instancias del servidor, habrá que reconsiderar la base de datos. Mantener el archivo en disco local, no en un volumen de red.

## API y comportamiento

La API será HTTP/JSON versionada bajo `/api/v1`. Las rutas siguientes son una guía conceptual, no un contrato implementado:

- `POST /api/v1/parties`: crear fiesta y, si el juego usa un teléfono de control, su credencial separada.
- `POST /api/v1/parties/{code}/rounds`: crear ronda.
- `POST /api/v1/parties/{code}/rounds/{round}/submissions`: enviar una respuesta mientras la ronda recibe envíos.
- Las acciones de avance, cierre o revelación que defina cada módulo; no se presupone que todos los juegos implementen las mismas transiciones.
- `GET /api/v1/parties/{code}/view`: obtener el estado y la información que ese juego permite mostrar a ese participante en el estado actual.

El servidor es autoritativo: no confía en que el navegador oculte datos o valide formularios. Las reglas y transiciones pertenecen al módulo de juego correspondiente y se validan en el servidor. Si existe una persona con rol de control, sus acciones requieren autorización separada del código compartible de participantes. Se deben rechazar transiciones inválidas y aplicar límites de tamaño. Los campos de respuesta se renderizan como texto escapado, nunca insertando HTML proporcionado por usuarios.

## Despliegue y operación

- Un único proceso Go escucha en una dirección/puerto configurables y sirve API y recursos estáticos.
- El directorio de datos y la ruta del archivo SQLite son configurables y deben residir en almacenamiento persistente del homelab.
- No se necesita Node.js en tiempo de ejecución. Las herramientas de desarrollo o empaquetado de JavaScript, si se agregan, no deben convertirse en dependencias del servicio en producción.
- En la primera etapa, limitar el acceso a la red local o a Tailscale privada y no publicar directamente el puerto del servicio en Internet.
- Mantener el archivo de base de datos en disco local del homelab, no en un sistema de archivos de red. El respaldo y la restauración, las migraciones por módulo y el mecanismo de arranque como servicio se concretarán con la implementación.

## Seguridad y privacidad

Los códigos compartidos sirven para unirse, no para administrar. Si el diseño final incluye credenciales de control, estas no deben aparecer en enlaces, logs ni respuestas públicas; su almacenamiento y transporte se implementarán con controles adecuados para el contexto local y, antes del acceso por Internet, con HTTPS y cookies seguras. Las acciones de escritura deberán tener protección contra CSRF si se autentican mediante cookies. La validación, la autorización y el escape de contenido pertenecen al servidor.

No se recopilarán datos personales innecesarios. El usuario con permisos de control (si se incluye en el flujo final) podrá moderar y borrar contenido. Publicar detrás de un proxy no sustituye la autenticación, la limitación de solicitudes ni el tratamiento seguro de cabeceras reenviadas; estos puntos deben revisarse antes de abrir el acceso externo.

## Decisiones pendientes

- Qué tipos de campo y plantillas de actividad hacen falta además de respuestas de texto.
- El comportamiento detallado del rol de control y las reglas para avanzar se definen individualmente en cada juego.
- Si una respuesta puede editarse o retirarse antes del cierre y cómo se identifica a quien la envió.
- Cuánto tiempo se conservan las fiestas y si se añade expiración automática.
- El máximo de participantes y el patrón de carga simultánea; el objetivo inicial son reuniones domésticas y habrá que medirlo con una prueba representativa.
- El contrato mínimo de módulos (registro, ciclo de vida, API, vista web y persistencia) y el procedimiento de migraciones de cada juego.
- Ritmo de **Yo nunca nunca**: rondas opcionales, calentamiento, subida gradual de picante, frases ligeras de recuperación y un final atrevido solo con consentimiento del grupo. Es una mejora futura; el prototipo actual no cuenta rondas ni ordena frases.
- Estructura de partidas, participantes digitales y puntos: considerar solo después del feedback de la prueba en Tailscale y de acordar criterios de calidad; no asumir que son necesarios.
- Estándar de calidad visual y de contenido requerido antes de promover el prototipo a un producto de producción.
- El proxy, dominio, TLS y reglas de red disponibles en el homelab; se investigarán en la sesión futura indicada en el README.
