# Rackhand brand

The mark is a rack seen from the front: two rails, three units, and a status light on each. It's drawn on a 32 by 32 grid so it stays sharp as a favicon.

## Files

| File | Use |
| --- | --- |
| `svg/rackhand-mark.svg` | The app icon: white mark on a steel blue tile. Also `public/favicon.svg`. |
| `svg/rackhand-mark-mono.svg` | One colour, no tile, for print or a light background. |
| `png/rackhand-mark-512.png`, `-192`, `-180` | App icons and social previews. |

## Colour

| Name | Hex | Use |
| --- | --- | --- |
| Steel blue | `#2563eb` | The tile, the primary button, links. `#60a5fa` in dark mode. |
| Slate 900 | `#0f172a` | Text, and the mono mark. |
| Slate 50 | `#f8fafc` | Page background. |
| Up | `#15803d` | A service that answers. |
| Down | `#b91c1c` | A service that doesn't. Only for that. |

The rack drawing has its own slate tokens (`--rack`, `--rack-slot`, `--device`) in `resources/css/app.css`.

## Type

The app uses the system font stack, so it loads nothing and looks at home on every device. The wordmark is the word Rackhand in the same font at semibold weight, next to the mark.

## Rules

- Keep the tile's rounded corners and the mark's proportions. Don't add effects.
- A theme may recolour the app, but the README and the image keep these colours.
- Don't put the mark on artwork Rackhand doesn't own the rights to.
