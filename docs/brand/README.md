---
title: Brand
---

# Gleipnet brand

The product name is **Gleipnet** (CLI `gleip`), chosen by the owner on
2026-12-19. It replaces the working name `ciscoctl`, because the tool will
configure FRR and other vendors after Cisco. The code was renamed in
[ADR-0017](../adr/0017-product-name-gleipnet.md).

## Name

In Norse myth, Gleipnir is the thin ribbon the gods forged that nothing could
break; it held the wolf Fenrir. Gleipnet binds every network device to its
declared intent the same way: drift is blocked, changes are safe, and the
network stays as written.

GitHub check (2026-12-19): no user or organization named `gleipnet` and no
repositories with the name. Trademarks are not checked yet.

## Domains

Checked 2026-12-19 against each registry's RDAP service and public DNS
(8.8.8.8). None are registered yet; none have been bought.

| Domain | Registry (RDAP) | DNS |
| --- | --- | --- |
| gleipnet.com | Verisign: 404, not registered | non-existent domain |
| gleipnet.io | Identity Digital: 404, not registered | non-existent domain |
| gleipnet.dev | Google Registry: 404, not registered | non-existent domain |

A registry can still reserve a name or price it as premium; the registrar's
checkout is the final answer. `.dev` requires HTTPS for every site (HSTS
preload), which GitHub Pages provides.

### Prices

Live quotes taken 2026-12-19, USD. Cloudflare from its Registrar API
domain check (all three `registrable: true`, tier `standard`, not premium);
Porkbun from its public pricing API. Nothing has been bought.

| Domain | Cloudflare 1st year | Cloudflare renewal | Cloudflare 10 years | Porkbun 1st year | Porkbun renewal |
| --- | --- | --- | --- | --- | --- |
| gleipnet.com | $11.17 | $11.17 | $111.70 | $11.81 | $11.81 |
| gleipnet.dev | $8.20 | $12.20 | $118.00 | $8.75 | $12.87 |
| gleipnet.io | $32.00 | $50.00 | $482.00 | $28.12 | $51.80 |

Notes:

- Multi-year registration costs the same per year (first year plus renewals).
  Its value is locking today's price against registry increases. The maximum is 10 years.
- `.io` is the British Indian Ocean Territory country code. The 2024 UK–Mauritius
  agreement puts its long-term future in doubt, so register it yearly, if at all.
- Cloudflare is the cheapest on `.com` and `.dev`, and its DNS can serve the
  GitHub Pages docs site.

## Logo concept

![Gleipnet logo concept](logo-concept.svg)

**Rough concept, not final artwork.**

- **Ribbon.** One unbroken strand loops through every node: Gleipnir, the binding that cannot break.
- **Six nodes.** Sites in a mesh. The crossing strands are the links between regions.
- **Paw.** Fenrir underneath, held in check by the network ribbon. It is muted so the ribbon stays the main mark.
- **Colours.** Deep teal `#0F4C5C` with a light aqua ribbon `#5FD0C8`. The paw is grey `#C9D3D8`, or `#3A4A52` in dark mode.
- **App icon.** Only the knot over a darker paw, so it reads at small sizes.

Before final use, a designer should:

- redraw the knot with true over-and-under weaving;
- set the wordmark in a chosen typeface;
- produce favicon, social and monochrome variants.

Other directions sketched and set aside: a bound paw alone, a "G" tied from one
strand, and a minimal three-loop knot.
