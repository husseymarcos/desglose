<p align="center"><img src="brand/export/web/icon-512.png" alt="Ícono de Desglose: un ticket de vidrio con tres renglones" width="160" /></p>

<h1 align="center">Desglose</h1>

Propuestas de ahorro para vender terminales POS. El gestor carga lo que el comercio paga hoy y manda por WhatsApp un link o un PDF con la diferencia en pesos.

Dominio elegido: `desglose.online`.

El spec completo está en el [issue #1](https://github.com/husseymarcos/desglose/issues/1) y el trabajo está partido en sus sub-issues.

## Levantar la app

Hace falta Go 1.27 y Node 22.18 o más.

```shell
cp .env.example .env
npm ci
go run . key:generate
go run . migrate
npm run dev
```

Queda en `http://localhost:8000`. Los mails no se mandan: salen en el log.

## Documentos

- [AGENTS.md](AGENTS.md): por dónde empezar e invariantes
- [GLOSSARY.md](GLOSSARY.md): vocabulario del dominio
- [docs/BRAND.md](docs/BRAND.md): colores, ícono y tono
- [DESIGN.md](DESIGN.md) y [galería local](http://localhost:8000/design-system) del sistema de diseño.
