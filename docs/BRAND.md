# Marca

**Desglose**, siempre con mayúscula inicial y sin "app". Claridad primero: se muestra la cuenta y después la conclusión.

## Ícono

Un ticket de vidrio sobre azul, con tres renglones que se achican. El último, en verde, es lo que se ahorra. Sin mascota ni ojos. No lo redibujes ni le agregues texto.

- Master: `brand/icon-master.png` (1024 px). Es una imagen, no un vector.
- Tamaños para web, iOS y macOS: `brand/export/`. Las etiquetas están en `brand/export/web/head.html`.

## Colores
La paleta vigente de la interfaz está en [system.css](../resources/css/system.css). Consultá [el sistema de diseño](../DESIGN.md) para modificarla. La tabla siguiente documenta la paleta original de marca.

Los azules y el verde salen del ícono. El resto es una propuesta inicial.

| Token | Hex | Uso | Contraste |
|---|---|---|---|
| `brand` | `#0A4DFF` | Acción principal, links | Texto blanco: 5,97 |
| `ink` | `#0B1533` | Texto | Sobre blanco: 17,96 |
| `muted` | `#5A6684` | Texto secundario | Sobre `surface`: 5,34 |
| `surface` | `#F4F7FF` | Fondo | |
| `mint` | `#8DF5B5` | Fondo del ahorro, con texto `ink` | 13,56 |
| `saving` | `#0B7A43` | Ahorro como texto | Sobre blanco: 5,41 |
| `danger` | `#B42318` | Errores y ahorro negativo | Sobre blanco: 6,57 |

`mint` nunca va como texto sobre blanco. El ahorro se marca con signo y palabra, además del color.

En la propuesta, el logo y el color del workspace van primero. Desglose aparece solo en el pie.

## Texto

- Español rioplatense, con voseo.
- Primero los pesos, después el porcentaje: "Ahorrás $ 84.300 por mes".
- Tipografía Geist, con cifras tabulares en tablas y montos.
- "Estimado" se dice siempre que el dato no sale de una liquidación.
- Nada de "el mejor precio" ni promesas sobre la competencia.
