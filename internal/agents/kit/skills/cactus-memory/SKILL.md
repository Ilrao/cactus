---
name: cactus-memory
description: Memoria persistente entre sesiones con Engram (servidor MCP "engram"). Usala al empezar un trabajo para recordar lo que ya se sabe, y al terminar para guardar decisiones, causas de errores y preferencias del usuario.
---

# Memoria con Engram

Engram guarda observaciones en `~/.engram/engram.db` (SQLite, local) y las
expone por MCP. Todos los agentes de esta compu comparten la misma memoria.

## Recordar (al empezar)

1. `mem_context`: lo reciente del proyecto o de la compu.
2. `mem_search` con palabras del pedido.
3. `mem_get_observation` para leer completo lo que sirva.

## Guardar (con criterio)

Guardá lo que costó averiguar y va a servir de nuevo:

- decisiones y su porqué,
- la causa de un error que no era obvia,
- restricciones reales del sistema o del hardware,
- preferencias del usuario,
- trabajo pendiente que se va a retomar.

No guardes secretos, contraseñas, tokens, datos personales, suposiciones ni
salidas enteras de comandos, ni cada paso de rutina.

Antes de guardar, buscá si ya existe el tema: si existe, actualizalo
(`mem_update`, mismo `topic_key`) en vez de duplicarlo. `mem_save` lleva:

- `title`: corto y fácil de buscar.
- `type`: bugfix, decision, architecture, discovery, pattern, config o preference.
- `scope`: project (este repo), personal (el usuario) o global.
- `content`: **Qué**, **Por qué**, **Dónde** y **Aprendido**.

## Cerrar

Al terminar un trabajo largo o antes de pasarlo a otra sesión:
`mem_session_summary` con objetivo, descubrimientos, lo hecho, lo que falta y
los archivos importantes. Después de compactar el contexto, guardá el resumen y
volvé a llamar a `mem_context`.

La memoria es para vos: nunca reemplaza la respuesta al usuario.

## Desde la terminal

`engram search <texto>`, `engram context`, `engram stats`, `engram tui`.
