# Juego de fiestas

Aplicación web ligera para sustituir cartas o formularios en actividades presenciales: los invitados envían respuestas y reciben información dinámica del juego en sus propios teléfonos. Las primeras versiones no tendrán una pantalla común ni una pantalla de anfitrión; la interacción del juego sigue ocurriendo en persona.

## Arquitectura propuesta

- **Servidor:** Go, un solo proceso para API HTTP/JSON y recursos web.
- **Cliente:** HTML, CSS y JavaScript nativo en el navegador; sin Node.js en producción.
- **Juegos:** módulos independientes dentro de una aplicación Go única, con contratos compartidos mínimos.
- **Persistencia:** SQLite local en el homelab, configurado para lecturas concurrentes y escrituras breves.
- **Despliegue inicial:** acceso desde la red local. No exponer directamente el servicio a Internet.

La arquitectura, los flujos, los límites del MVP y las decisiones pendientes están en [docs/arquitectura.md](docs/arquitectura.md).

## Pendiente para una sesión futura: publicar mediante el proxy inverso

Asignar a un agente en una sesión futura la integración con el reverse proxy que ya existe en el homelab. Antes de publicar, deberá identificar la configuración real del proxy, la red y el dominio disponibles; no asumir una tecnología concreta.

Alcance de esa tarea:

- Configurar un hostname público con HTTPS/TLS y encaminamiento al servicio Go.
- Mantener el puerto del servicio fuera del acceso directo desde Internet; restringirlo al proxy o a la red privada.
- Revisar DNS, firewall y cabeceras reenviadas, sin confiar en cabeceras que no provengan del proxy autorizado.
- Verificar acceso desde fuera de la red local y documentar cómo desplegar, comprobar salud y revertir el cambio.
- Confirmar antes de abrir acceso que la autenticación/autorización del rol de control (si lo hay), la protección CSRF, la validación y los límites de solicitudes son adecuados. El proxy por sí solo no protege la aplicación.

Esta integración no forma parte del MVP local y no debe bloquear el diseño ni el desarrollo inicial. No publicar el servicio hasta completar y verificar esta tarea.
