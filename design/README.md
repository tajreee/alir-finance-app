# Design

`finance-prototype-b.figcraft` is the chosen design, in a light and a dark theme. Open it in FigCraft, click a Login screen, and press Shift + Space. `finance-prototype.figcraft` is the first version, kept for comparison.

All numbers are sample data. The prototype still says "Finance". The app is called **Alir**.

## Colours

| Name | Use | Light | Dark |
|---|---|---|---|
| `canvas` | Page background | `#EEF2F0` | `#0C1614` |
| `surf` | Cards | `#FFFFFF` | `#14211E` |
| `raised` | Selected menu item, round buttons | `#FFFFFF` | `#1E302B` |
| `ink` | Main text | `#10201C` | `#EAF2EF` |
| `sec` | Secondary text | `#4A5B56` | `#B1C2BC` |
| `soft` | Labels and hints | `#61726C` | `#8FA39C` |
| `rule` | Lines inside cards | `#E4EAE7` | `#243530` |
| `line` | Borders of buttons | `#CBD6D1` | `#3A4E48` |
| `field` | Form fields | `#F4F7F5` | `#1B2B27` |
| `pill` | Filters, empty calendar days | `#F1F5F3` | `#1E302B` |
| `track` | Empty part of a bar | `#EAF0ED` | `#26382F` |
| `sel` | Selected choice | `#E7F2ED` | `#1E3A32` |
| `accent` | Links, income, focus | `#14614F` | `#8FE3C2` |
| `mid` | Dark panel, top | `#10503F` | `#14594A` |
| `deep` | Dark panel, bottom | `#0A2E28` | `#0B2C26` |
| `bad` | Text about a problem | `#B3261E` | `#FF9A90` |
| `badbar` | Bar over its limit | `#B3261E` | `#E0594E` |
| `warn` | Text about a warning | `#8F5B00` | `#F0C987` |
| `badbg` | Error message | `#FBECEA` | `#3A1D1B` |
| `warnbg` | Warning message | `#FBF3E0` | `#352B17` |

The calendar uses five steps from little to much spending. Light: `#F1F5F3`, `#D3E8DF`, `#9FD0BD`, `#4F9F86`, `#14614F`. Dark: `#1B2B27`, `#1D463B`, `#28705C`, `#4CA88C`, `#8FE3C2`.

## Categories

The colours follow rupiah notes. In the dark theme, bars are 30% lighter. A category that the user adds gets the next colour that is not used yet.

| Category | Colour | Icon ([Lucide](https://lucide.dev)) |
|---|---|---|
| Housing | `#1F4E9E` | `house` |
| Food | `#14714A` | `utensils` |
| Bills | `#6A3FA0` | `receipt-text` |
| Shopping | `#A8560F` | `shopping-bag` |
| Entertainment | `#A63A74` | `clapperboard` |
| Transport | `#6F6D0C` | `train-front` |
| Health | `#51625E` | `heart-pulse` |
| Other expenses | `#51625E` | `gift` |
| Salary | `#10503F` | `briefcase` |
| Other income | `#10503F` | `coins` |

Red and amber are only for problems, always together with words or an icon.

## Text

Inter, with digits of equal width (`tnum`) so that amounts line up. Amounts are written like `Rp 1.250.000`.
