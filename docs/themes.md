# Themes

Rackhand's own look is cool slate with a steel blue accent. A theme changes it without a rebuild, in two ways that stack:

1. **A theme file** set with `RACKHAND_THEME_CSS`, such as one mounted from a Kubernetes ConfigMap. Fonts and images it needs go in the folder named by `RACKHAND_THEME_ASSETS`, and the CSS refers to them as `/theme/assets/<file>`.
2. **Custom CSS** saved under **Settings > Theme**, which loads after the file.

Both load after the built-in styles, on every page including sign-in, so a theme can change any token. **Settings > Theme** also sets the title shown in the sidebar and browser tab.

## Tokens

The pages use shadcn/ui tokens: `--background`, `--foreground`, `--card`, `--primary`, `--primary-foreground`, `--muted`, `--muted-foreground`, `--accent`, `--border`, `--input`, `--ring`, `--success`, `--warning`, `--destructive`, `--info`, and `--radius`. Fonts are `--theme-font-sans`, `--theme-font-heading` and `--theme-font-mono`. The rack drawing has its own: `--rack` and `--rack-foreground` for the frame and rails, `--rack-slot` for empty units, `--device` and `--device-foreground` for the face of a device, `--device-edge` for its rack ears, and `--device-detail` for the drive bays, ports and grilles drawn on it. Those device tokens draw devices that have no faceplate. Faceplates use their own materials: `--plate-white` (cloud-managed gear), `--plate-silver` (trim and slatted bezels), `--plate-graphite` and `--plate-black` (switches, servers, panels), `--plate-port` (empty sockets), `--plate-label` (write-on strips), `--plate-screen`, `--plate-glow`, `--plate-led` and `--plate-led-warn` (screens and lights). The planner's drawing surface is `--workspace` with dots in `--workspace-dot`.

For styling beyond tokens, these elements carry a `data-slot`: `card` (every panel), `service-tile` (a tile on Home, with `data-status` of `up`, `down` or `unknown`), `rack` (a drawn rack) and `device` (a device in it, with `data-kind`, `data-faceplate` when it has one, and `data-planned` when it's planned), `workspace` (the planner's drawing surface) and `wiring` (the wiring diagram). Headings are plain `h1`, `h2` and `h3`.

Set light values on `:root` and dark values on `.dark`:

```css
@font-face {
    font-family: 'Lab Sans';
    src: url('/theme/assets/lab-sans.woff2') format('woff2');
}

:root {
    --theme-font-heading: 'Lab Sans', sans-serif;
    --primary: #ee1515;
    --primary-foreground: #ffffff;
}

.dark {
    --background: #1b1d2a;
    --card: #252a3b;
    --primary: #ffcb05;
    --primary-foreground: #1b1d2a;
}
```

Keep artwork you don't own the rights to out of a public repository; mount it from a private one instead.

## App icon and name

Installed on a phone or computer, Rackhand takes its name from the title under **Settings**. To give the installed app your theme's icon, put `icon-192.png` and `icon-512.png` (square PNGs at those sizes) in the `RACKHAND_THEME_ASSETS` folder. Without them it uses Rackhand's own icon. On an iPhone, remove the Home Screen icon and add it again after changing either one.
