# Sistema de diseño de Desglose

Abrí [/design-system](http://localhost:8000/design-system) en desarrollo. La página también existe en tests. Usa datos ficticios y los mismos componentes que la aplicación.

## Dónde cambiar cada cosa

- [system.css](resources/css/system.css) define los colores, la tipografía, los radios, el alto de los controles y la composición de las fichas. Usá los nombres de este archivo en los pedidos y en Tailwind. Agregá acá los valores nuevos.
- [ui.tsx](resources/js/components/ui.tsx) define las acciones, los campos y sus estados.
- [ProposalDeck.tsx](resources/js/components/ProposalDeck.tsx) define el contenido y el comportamiento de las fichas. Se abre una a la vez. El azul identifica la ficha abierta y el texto indica el estado.
- [DesignSystem.tsx](resources/js/pages/DesignSystem.tsx) muestra los componentes. Sumá ejemplos ahí cuando cambies el sistema. Evitá copiar estilos en la galería.
- [Marca](docs/BRAND.md) define el ícono, la voz y cómo presentar importes. La identidad del workspace se conserva en las propuestas públicas.

## Cómo pedir ajustes

«En Fichas, hacé más chico el nombre del comercio». Cambia merchant-name.

«Cambiá la línea inferior de los campos». Cambia line-control.

«Dale más espacio al monto mensual». Cambia monthly-amount sin modificar el cálculo ni el signo.

Antes de entregar, comprobá en 360 px el nombre largo, un ahorro negativo y uno cero. Verificá también que las fichas se puedan recorrer con teclado.

## Identidad visual

Usá azul del ícono (brand, #0A4DFF), tinta (ink) y blanco (paper). Los fondos suaves y textos secundarios se derivan de esos colores. Reservá danger para errores, costos adicionales y acciones destructivas. El logo y las marcas de las redes conservan sus colores.

## Controles de Línea

Menú mantiene el valor del formulario en un select oculto. Ojo abre y cierra el párpado al mostrar la contraseña. Zona acepta imágenes por toque o arrastre. Muestras queda dentro de Personalizar color en Ajustes y admite un HEX propio. Sí/No usa dos opciones de radio. Dial deja una abertura entre 0 y 100 y se acompaña con la entrada exacta en el simulador.

## Botones · Vidrio limpio

Cápsula `999px` con texto centrado, brillo superior sutil y sin sombra exterior. `primaryButton` usa degradado de `brand` con bisel interior; `secondaryButton` y `dangerButton` usan fondo teñido con anillo interior fino; `menuButton` usa blanco con borde fino; `textLink` subraya en `brand` y refuerza el trazo al pasar el cursor.

## Landing e ingreso

La landing (`Welcome.tsx`) sigue **Directo**: entrada azul de marca con vista previa del mensaje de WhatsApp y hoja blanca abajo con las acciones en celular. El ingreso (`Login.tsx` + `AuthLayout.tsx`) sigue **Deslizar**: pantalla blanca directa en celular, tarjeta centrada en escritorio, saludo en vivo según el correo y deslizador táctil «Deslizá o tocá para entrar».
