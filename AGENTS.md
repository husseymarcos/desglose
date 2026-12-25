# Desglose

Un gestor de POS arma una propuesta de ahorro y la manda por WhatsApp como link o PDF.

## Antes de tocar código

1. Leé el spec: `gh issue view 1`. Manda sobre cualquier otro documento.
2. Elegí un issue `ready-for-agent` sin bloqueos abiertos: `gh issue view <n> --json title,body,blockedBy`.
3. Leé [GLOSSARY.md](GLOSSARY.md) y usá esos nombres en código, tests y PRs.
4. Para interfaz o PDF, leé [docs/BRAND.md](docs/BRAND.md).

## Invariantes

- Plata en centavos `int64`, tasas en puntos básicos `int64`. Nunca `float`.
- Toda la cuenta vive en `internal/rates/`, Go puro, sin HTTP ni base. La web, el simulador y el PDF muestran lo que devuelve; ninguno recalcula, tampoco en TypeScript.
- Una tasa siempre lleva su plazo de acreditación.
- Una propuesta compartida no cambia nunca. Para corregirla se duplica.
- Un ahorro cero o negativo se muestra tal cual.
- Toda tabla de dominio lleva `workspace_id` y toda consulta filtra por él.
- El comercio no tiene cuenta. Lo que ve sale solo del token.

## Stack

Laravel for Go (`go.laravel.com`), SQLite, Inertia con React, TypeScript y Tailwind. No es Laravel PHP: leé la documentación instalada con `go list -m -f '{{.Dir}}/docs' go.laravel.com` y no adivines APIs.

Bulto (`husseymarcos/bulto`) y Liquida (`husseymarcos/liquida`) usan el mismo stack. Buscá ahí un patrón antes de inventar uno. El spec dice qué mirar en cada uno.

Antes de tocar un área, leé su skill en `.agents/skills/`. Los textos del framework se traducen en `lang/es.json`; después de actualizarlo, `go run . lang:publish es` agrega los nuevos.

## Verificar

`go test ./...`, `go vet ./...`, `gofmt -l .`, `npm run types:check`, `npm run check`, `npm run build`. CI corre lo mismo en cada PR.

`npm run dev` levanta la app; los pasos previos están en el [README](README.md). Los tests usan SQLite en memoria (`.env.testing`).

## Convenciones

- Interfaz en español rioplatense, con voseo. Código en inglés.
- Los PR se mergean con squash.
- Nunca subas liquidaciones ni datos reales de comercios al repo. En los tests, inventalos.
