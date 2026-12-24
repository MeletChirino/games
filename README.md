# Juego de fiestas

Aplicación web ligera para sustituir cartas o formularios en actividades presenciales: los invitados envían respuestas y reciben información dinámica del juego en sus propios teléfonos. Las primeras versiones no tendrán una pantalla común ni una pantalla de anfitrión; la interacción del juego sigue ocurriendo en persona.

## Arquitectura propuesta

- **Servidor:** Go, un solo proceso para API HTTP/JSON y recursos web.
- **Cliente:** HTML, CSS y JavaScript nativo en el navegador; sin Node.js en producción.
- **Juegos:** módulos independientes dentro de una aplicación Go única, con contratos compartidos mínimos.
- **Persistencia:** SQLite local en el homelab, configurado para lecturas concurrentes y escrituras breves.
- **Despliegue inicial:** acceso por red local o Tailscale privado. No exponer directamente el servicio a Internet.

La arquitectura, los flujos, los límites del MVP y las decisiones pendientes están en [docs/arquitectura.md](docs/arquitectura.md).

## Alcance de la prueba en el homelab

Por ahora, **un teléfono** muestra y avanza el mazo; las respuestas e interacciones de todas las personas siguen siendo presenciales. La app todavía no administra participantes, cuentas, partidas/salas, rondas ni puntos. El objetivo del próximo uso es recibir el primer feedback real mediante acceso privado por Tailscale, no declarar el producto listo para producción. No ampliar esta versión antes de revisar ese feedback y acordar el alcance y los criterios de calidad con el usuario.

## Probar Yo nunca nunca

Requiere Go. Desde la raíz del repositorio, inicia el servidor para que otros dispositivos de la misma red Wi-Fi puedan conectarse:

```sh
go run ./cmd/fiesta -addr :8080
```

Abre `http://localhost:8080` en esta computadora. En el teléfono, abre `http://<IP-local-de-esta-computadora>:8080` si ambos están en la misma Wi-Fi. Para usarlo durante la fiesta por Tailscale, conecta el teléfono y el homelab al mismo tailnet y usa el nombre o la IP privada de Tailscale con el puerto `8080`. No hagas port-forward público. La frase actual se sincroniza entre teléfonos. El idioma es por teléfono; el nivel máximo de picante es compartido por el grupo y empieza en **Con chispa**. La pantalla de juego queda enfocada en la frase; **Proponer una frase** abre una página aparte.

El botón **Reportar como baneada** pide confirmación y marca `banned: true` en la frase correspondiente de `games/yo-nunca-nunca/frases.json`; esa frase deja de aparecer hasta que la revises. Para rehabilitarla, cambia el valor a `false` y reinicia el servidor. Cualquier teléfono conectado puede reportar, así que el diálogo aclara que el cambio afecta al grupo.

Las frases publicadas están en `games/yo-nunca-nunca/frases.json`, sin categorías. Las propuestas se guardan en `games/yo-nunca-nunca/frases-pendientes.json`, con `id`, `text`, `language`, `submittedAt` y `status: "pending_review"`; no se asignan traducciones ni picante y no entran al juego hasta revisarlas. El procedimiento para que un agente las limpie, califique, traduzca y publique está en [docs/curacion-frases.md](docs/curacion-frases.md). Después de aprobarlas, actualiza `frases.json` con `banned: false` y reinicia el servidor para cargar el catálogo revisado. El estado de la partida sigue en memoria y se reinicia al reiniciar el servidor. Puedes cambiar la ruta de propuestas con `-pending-file`. No reenvíes el puerto del prototipo a Internet.

## Mejoras posteriores: partidas, puntos y ritmo

El prototipo actual solo sortea frases y aplica un nivel máximo. No tiene partidas estructuradas, lista digital de participantes, puntos, contador de ronda ni secuencia de intensidad. Son mejoras posteriores; no se implementan antes del feedback de la primera fiesta y de acordar criterios de calidad. Pueden diseñarse para conservar el flujo de un solo teléfono.

Posibles piezas para una versión posterior:

- Añadir rondas/partidas opcionales y, solo si aportan valor al grupo, participantes o puntos. No convertirlas en requisitos del prototipo de un solo teléfono.

Punto de partida para probar en una fiesta:

- Terminar una ronda después de **10 frases** o unos **10–15 minutos**, lo que ocurra primero, y preguntar si el grupo quiere otra. Permitir terminar antes.
- Abrir con **3–5 frases de nivel 0–1**. Si el grupo está cómodo, probar aproximadamente **una frase de nivel 2 por cada 3 de nivel 0–1**; después de cualquier frase 2, poner una frase ligera como descanso.
- El nivel **3** no entra en la escalada automática: reservarlo para una ronda final opcional, solo si el grupo quiere subir el tono. Si hay pases o baja la energía, volver a nivel 0–1 o terminar.
- Las historias siguen siendo voluntarias; si alguien comparte una, escucharla y continuar, sin pedir explicaciones al resto.

Es una hipótesis inicial, no una fórmula universal. Las guías consultadas recomiendan empezar con preguntas fáciles, subir solo si el grupo responde bien y tener preguntas de reinicio preparadas; también sugieren rondas cortas y fáciles de terminar. Referencias: [Never Have I Ever: Question Ladder in Five Rounds](https://neverhaveiever.org/blog/never-have-i-ever-question-ladder-in-five-rounds), [Party Whammy: duración, pases e historias opcionales](https://partywhammy.com/faqs/games-and-activities/how-do-you-play-never-have-i-ever-with-friends-family-or-coworkers/) y [GameDesign.gg: rondas cortas y reiniciables](https://gamedesign.gg/articles/social-and-party-game-design/).

## Pendiente para una sesión futura: publicar mediante el proxy inverso

Asignar a un agente en una sesión futura la integración con el reverse proxy que ya existe en el homelab. Antes de publicar, deberá identificar la configuración real del proxy, la red y el dominio disponibles; no asumir una tecnología concreta.

Alcance de esa tarea:

- Configurar un hostname público con HTTPS/TLS y encaminamiento al servicio Go.
- Mantener el puerto del servicio fuera del acceso directo desde Internet; restringirlo al proxy o a la red privada.
- Revisar DNS, firewall y cabeceras reenviadas, sin confiar en cabeceras que no provengan del proxy autorizado.
- Verificar acceso desde fuera de la red local y documentar cómo desplegar, comprobar salud y revertir el cambio.
- Confirmar antes de abrir acceso que la autenticación/autorización del rol de control (si lo hay), la protección CSRF, la validación y los límites de solicitudes son adecuados. El proxy por sí solo no protege la aplicación.

Esta integración no forma parte del MVP local y no debe bloquear el diseño ni el desarrollo inicial. No publicar el servicio hasta completar y verificar esta tarea.
