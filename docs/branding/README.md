# Relay logo exploration

Selected logo: **Link in blue**, chosen on 2026-12-04. `relay-logo.png` is the approved raster icon, used on the Web download pages as `web/public/assets/relay-icon.png`. Earlier concept boards are retained as exploration history.

Generated with the built-in image editing tool from `design/assets/connector-logo/link.png`. Final prompt: recolor the orange Link emblem to Relay blue (#388BFF), preserving the interlocking silhouette, negative space and dark icon background; add no text or annotation.

Bold exploration: `relay-bold-mno.png` retains the same App outer path while replacing detailed network symbols with substantial negative-space forms: M directional gateway, N continuous transit channel, O opposing exchange ports. Transparent SVG and PNG assets use the prefixes `m-gateway`, `n-transit`, and `o-exchange`. Reproduce using `source/render-bold.swift`.

Latest exploration: `relay-exact-outline-jkl.png` compares the original App logo with three Relay variants. These reuse the App master's exact outer path; only the internal cutouts change. `j-relay.svg`, `k-transfer.svg` and `l-network.svg` are transparent vector sources, with matching 1024px PNGs. J connects two endpoints through a central junction, K uses opposing transfer chevrons, and L connects four terminals to a central node. `source/render-exact-outline.swift` reproduces the PNG previews using native vector drawing, without image generation.

Current direction: retain the blue and the bold X family silhouette, while expressing a network and traffic relaying through an intermediary inside the X. The previous Dock center needs redesigning.

- `relay-concepts-abc.png`: initial Handoff, Hub and Relay R exploration.
- `relay-concepts-def.png`: network-focused Relay, Switch and Gateway exploration.
- `relay-concepts-ghi.png`: X-based Junction, Transit and Node exploration, following the clarified requirement to preserve the X silhouette.

Generated using the built-in image generation tool. These PNG boards are visual studies, not SVG masters or final application icons.

Prompt brief for A–C: blue geometric symbols on charcoal tiles; explore paired handoff arrows, converging routing branches, and a channel-cut R; avoid the previous Dock X silhouette.

Prompt brief for D–F: blue network and relay symbols on charcoal tiles; show connected endpoints and a clear intermediary through a three-node relay, a central network switch, or a transit gateway. Use bold simple geometry; avoid letters, play buttons, wireless waves, and X silhouettes.

Prompt brief for G–I: preserve an immediately recognizable bold X outer silhouette in blue on charcoal. Integrate network junctions and traffic forwarding into the X through a central relay diamond, a continuous transit channel, or terminal branches and a central node. Use chunky geometry with minimal negative-space cuts; avoid thin network diagrams and play triangles.
