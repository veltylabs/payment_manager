---
PLAN: "chore: avisos de reutilización de langc"
---

> Leer AGENTS.md en la raíz antes de cualquier cambio.
> Pendiente movido aquí al cerrar ARCHITECTURE_MASTER_PLAN (2026-12-07). **Espera una decisión del dueño:** `langc` pide
> componer con `fmt.Err` frases que hoy son errores constantes tipados (`const ErrX model.NotFound = "…"`), que no se pueden componer.
> Opciones: A) `langc` no avisa entre declaraciones de errores constantes tipados (frase entera, se traduce mejor); B) reescribir cada mensaje;
> C) volver a variables con `fmt.Err` (rompe el patrón de constantes).

Avisos de `langc sync .` (2026-12-07):
- Warning 'a card terminal payment' and 'card terminal payment' share 'card terminal payment' — already a key, reuse it: fmt.Err("card terminal payment", rest)
- 'already paid' and 'is already paid' share 'already paid' — already a key, reuse it: fmt.Err("already paid", rest)
- 'call failed' and 'card terminal call failed' share 'call failed' — already a key, reuse it: fmt.Err("call failed", rest)
- 'card payments for this reference go through the card terminal' and 'card terminal' share 'card terminal' — already a key, reuse it: fmt.Err("card terminal", rest)
- 'card terminal payments are not configured' and 'online payments are not configured' share 'payments are not configured' — already a key, reuse it: fmt.Err("payments are not configured", {card terminal | online})
- 'has nothing to pay' and 'the reference has nothing to pay' share 'has nothing to pay' — already a key, reuse it: fmt.Err("has nothing to pay", rest)
- 'invalid payment' and 'invalid payment method for this channel' share 'invalid payment' — already a key, reuse it: fmt.Err("invalid payment", rest)
- 'invalid payment method for this channel' and 'method for this channel' share 'method for this channel' — already a key, reuse it: fmt.Err("method for this channel", rest)
- 'invalid payment status transition' and 'status transition' share 'status transition' — already a key, reuse it: fmt.Err("status transition", rest)
- 'no card terminal device for this' and 'no card terminal device for this reference module' share 'no card terminal device for this' — already a key, reuse it: fmt.Err("no card terminal device for this", rest)
- 'no card terminal device for this reference module' and 'no charge reader for this reference module' share 'this reference module' — extract it: fmt.Err("this reference module", {no card terminal device for | no charge reader for})
- 'no card terminal device for this reference module' and 'reference module' share 'reference module' — already a key, reuse it: fmt.Err("reference module", rest)
- 'no charge reader for this' and 'no charge reader for this reference module' share 'no charge reader for this' — already a key, reuse it: fmt.Err("no charge reader for this", rest)
- 'not found' and 'payment not found' share 'not found' — already a key, reuse it: fmt.Err("not found", rest)
- 'payment gateway' and 'payment gateway call failed' share 'payment gateway' — already a key, reuse it: fmt.Err("payment gateway", rest)
- 'payment is not' and 'payment is not a card terminal payment' share 'payment is not' — already a key, reuse it: fmt.Err("payment is not", rest)
- 'the reference' and 'the reference has nothing to pay' share 'the reference' — already a key, reuse it: fmt.Err("the reference", rest)
