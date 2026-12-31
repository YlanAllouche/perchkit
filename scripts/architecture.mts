// Regenerate the standalone GitHub diagrams with Node 24+ from the repository root.
import { readFileSync, writeFileSync } from 'node:fs'

const plum = '#532941', paper = '#FFF6ED', muted = '#684E5D', line = '#E1CFC7'
const coral = '#EB7353', peach = '#FFCA8A', rust = '#963E2A'
const teal = '#23645D', mint = '#DFF1E9', sea = '#79B6A4', white = '#FFFDFC'
const sans = 'Arial, Liberation Sans, sans-serif'
const mono = 'ui-monospace, SFMono-Regular, Consolas, Liberation Mono, monospace'
const bird = readFileSync('favicon.svg', 'utf8').trim()
  .replace('width="64" height="64"', 'x="28" y="15" width="50" height="50"')

function text(x: number, y: number, value: string, size = 20, color = plum, bold = false, font = sans) {
  const escaped = value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
  return `<text x="${x}" y="${y}" font-family="${font}" font-size="${size}" font-weight="${bold ? 700 : 400}" fill="${color}">${escaped}</text>`
}

function box(x: number, y: number, w: number, h: number, fill = white, stroke = line, radius = 16) {
  return `<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="${radius}" fill="${fill}" stroke="${stroke}" stroke-width="1.6"/>`
}

function path(d: string, stroke = plum, width = 3, fill = 'none') {
  return `<path d="${d}" stroke="${stroke}" stroke-width="${width}" fill="${fill}" stroke-linecap="round" stroke-linejoin="round"/>`
}

function dot(x: number, y: number, r: number, fill: string) {
  return `<circle cx="${x}" cy="${y}" r="${r}" fill="${fill}"/>`
}

// Drawing arrowheads explicitly keeps line weights consistent in Markdown renderers.
function right(x: number, y: number, end: number, color: string) {
  return path(`M${x} ${y}H${end - 3}`, color, 3.2) +
    path(`M${end - 10} ${y - 7}l10 7-10 7`, color, 3.2)
}

const art = {
  globe: `
    <circle cx="32" cy="31" r="25" fill="${mint}"/>
    <path d="M8 24h48M8 38h48M32 6C16 17 16 45 32 56C48 45 48 17 32 6Z" stroke="${teal}"/>
    <path d="M43 40V19l17 14-9 1 7 12-6 3-6-12Z" fill="${peach}"/>`,
  laptop: `
    <rect x="8" y="10" width="48" height="37" rx="5" fill="${sea}"/>
    <rect x="13" y="15" width="38" height="28" rx="2" fill="${white}" stroke="none"/>
    <path d="M8 47H56L62 52Q62 56 56 56H8Q2 56 2 52Z" fill="${mint}"/>
    <path d="M27 47h10" stroke="${white}"/>
    <path d="M26 24v-2a6 6 0 0 1 12 0v2"/>
    <rect x="22" y="24" width="20" height="15" rx="3" fill="${peach}"/>`,
  page: `
    <rect x="6" y="10" width="52" height="44" rx="6" fill="${white}"/>
    <path d="M6 22h52M14 16h.1m6 0h.1m6 0h.1"/>
    <circle cx="40" cy="33" r="6" stroke="none" fill="${peach}"/>
    <path d="M11 48l14-17 9 11 6-4 13 10Z" stroke="none" fill="${sea}"/>
    <path d="M11 48l14-17 9 11 6-4 13 10" stroke="${teal}" stroke-width="2.5"/>`,
  api: `
    <rect x="6" y="9" width="52" height="46" rx="8" fill="#FFE2C8"/>
    <path d="M22 24l-9 8 9 8m20 0 9-8-9-8" stroke-width="4"/>
    <path d="M36 19l-8 26" stroke="${rust}" stroke-width="4"/>`,
  server: `
    <rect x="5" y="9" width="54" height="21" rx="5" fill="${white}"/>
    <rect x="5" y="34" width="54" height="21" rx="5" fill="${white}"/>
    <path d="M32 20h17M32 45h17"/>
    <circle cx="17" cy="19.5" r="4" stroke="none" fill="${coral}"/>
    <circle cx="17" cy="44.5" r="4" stroke="none" fill="${teal}"/>`,
  console: `
    <rect x="4" y="9" width="56" height="46" rx="6" fill="${plum}"/>
    <path d="M15 23l10 9-10 9" stroke="${peach}" stroke-width="4"/>
    <path d="M32 41h15" stroke="${white}" stroke-width="4"/>`,
  files: `
    <path d="M9 13v38q0 5 5 5h37q5 0 5-5V21H30l-7-8Z" fill="${coral}"/>
    <path d="M6 31h53l-4 22q0 3-5 3H14q-5 0-5-3Z" fill="${peach}"/>`,
  data: `
    <path d="M10 15v33c0 13 44 13 44 0V15Z" fill="${mint}"/>
    <ellipse cx="32" cy="15" rx="22" ry="9" fill="${sea}"/>
    <path d="M10 26c0 13 44 13 44 0M10 37c0 13 44 13 44 0"/>`,
  journal: `
    <rect x="9" y="8" width="39" height="48" rx="5" fill="${sea}"/>
    <path d="M17 8V56M25 19H40M25 26H36"/>
    <path d="M30 50L31 38L51 12Q54 8 58 11T59 18L39 44Z" fill="${peach}"/>
    <path d="M31 38L39 44M47 17L55 23"/>
    <path d="M30 50L31 44L35 47Z" fill="${plum}"/>`,
  invitation: `
    <path d="M5 25L29 7Q32 5 35 7L59 25V48Q59 55 53 55H11Q5 55 5 48Z" fill="${coral}"/>
    <path d="M13 30V14H51V30Z" fill="${white}"/>
    <path d="M32 35C16 25 27 17 32 24C37 17 48 25 32 35Z" fill="${coral}" stroke="none"/>
    <path d="M5 25L31 41H33L59 25V48Q59 55 53 55H11Q5 55 5 48Z" fill="${peach}"/>
    <path d="M8 53L25 39M56 53L39 39"/>`,
  lock: `
    <path d="M17 27V17a15 15 0 0 1 30 0v10" stroke="${white}" stroke-width="5"/>
    <rect x="9" y="24" width="46" height="36" rx="7" fill="${peach}"/>
    <circle cx="32" cy="39" r="4" fill="${plum}"/>
    <path d="M32 43v6" stroke-width="4"/>`,
}

function icon(name: keyof typeof art, x: number, y: number, width = 56) {
  return `<g transform="translate(${x} ${y}) scale(${width / 64})" fill="none" stroke="${plum}" stroke-width="3" stroke-linecap="round" stroke-linejoin="round">${art[name]}</g>`
}

// A small landscape ties the figures to Perchkit's Field Guide mark.
function save(file: string, title: string, description: string, height: number, rows: string[]) {
  const scene = [
    dot(885, 43, 27, peach),
    path('M700 77Q757 35 806 53T884 56Q952 25 1000 51V78H700Z', 'none', 0, '#B4D8C3'),
    path('M765 78Q795 55 833 60T914 54Q959 39 1000 60V78Z', 'none', 0, sea),
    path('M871 78Q945 53 1000 68v10Z', 'none', 0, teal),
    path('M792 24q7-1 12 6 4-8 13-8m8 15q5-1 8 4 3-6 9-6', plum, 2.5),
  ]
  writeFileSync(`docs/images/${file}.svg`, `<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="${height}" viewBox="0 0 1000 ${height}" role="img" aria-labelledby="title desc">
<title id="title">${title}</title>
<desc id="desc">${description}</desc>
<rect width="1000" height="${height}" rx="20" fill="${paper}"/>
${bird}
${text(89, 51, title, 31, plum, true)}
${scene.join('\n')}
${path('M0 78H1000', line, 1.5)}
${rows.join('\n')}
</svg>\n`)
}

save('requests', 'How visitors reach an app',
  'Internet guests use Tailscale Funnel. Direct tailnet connections can reach the same mixed app or a private node. After checking access, the gateway serves a file or invokes the app Lambda.', 500, [
  icon('globe', 24, 143),
  text(92, 164, 'Internet guest', 22, plum, true),
  text(92, 193, 'Tailscale Funnel', 20, rust),
  right(262, 169, 324, rust),

  icon('laptop', 24, 329),
  text(92, 349, 'Tailnet device', 22, plum, true),
  text(92, 378, 'Direct Tailscale', 20, teal),
  text(92, 403, 'Peer via WhoIs', 18, muted),
  path('M262 357H282V247H316', teal, 3.2),
  right(310, 247, 324, teal),
  right(282, 357, 324, teal),
  dot(282, 357, 5, teal),

  box(336, 102, 344, 177, '#FFEAD9', '#E6A07D'),
  icon('server', 353, 116, 36),
  text(400, 142, 'apps.example.ts.net', 20, plum, true, mono),
  path('M358 162H658', '#E6BAA4', 1.5),
  ...[['/welcome/', 'Public'], ['/rsvp/', 'Invitation only'], ['/blog/', 'Mixed access']].map(
    ([slug, access], i) => text(358, 193 + i * 32, slug, 20, rust, true, mono) + text(490, 193 + i * 32, access, 20)),

  box(336, 300, 344, 115, mint, '#85B5A7'),
  icon('server', 353, 314, 36),
  text(400, 340, 'private.example.ts.net', 20, plum, true, mono),
  path('M358 359H658', '#A5CBBE', 1.5),
  text(358, 392, '/notes/', 20, teal, true, mono),
  text(490, 392, 'Private access', 20),

  path('M680 191H702V357H680M702 274H725M725 191V357', plum),
  ...[191, 357].map(y => right(725, y, 749, plum)),
  icon('page', 764, 120, 49),
  text(766, 197, 'Site files', 24, plum, true),
  text(766, 226, 'The gateway serves', 20, muted),
  text(766, 251, 'HTML, CSS and JS.', 20, muted),
  icon('api', 764, 285, 49),
  text(766, 363, 'API requests', 24, plum, true),
  text(766, 392, 'The gateway calls', 20, muted),
  text(766, 417, 'an optional Lambda.', 20, muted),

  path('M32 438H968', line, 1.5),
  text(32, 474, 'Mixed access', 20, teal, true),
  text(184, 474, 'Anyone can read the blog. Only organizers verified over Tailscale can publish.', 20, muted),
])

save('architecture', 'How a creator publishes a release',
  'The connected CLI builds locally and uploads over Tailscale. The private management API verifies the creator and uses its AWS permissions to stage files, publish an optional Lambda and activate the release in DynamoDB. Visitor nodes consult the registry for each request.', 564, [
  box(30, 106, 342, 149),
  icon('console', 47, 119, 45),
  text(105, 150, 'Local CLI', 24, plum, true),
  text(52, 191, 'perchkit deploy blog', 20, rust, true, mono),
  text(52, 226, 'Build the site and API bundle.', 20, muted),

  text(402, 165, 'Tailscale', 20, teal, true),
  right(382, 181, 503, teal),
  text(409, 211, 'HTTPS', 18, teal),

  box(516, 106, 454, 149, mint, '#85B5A7'),
  icon('server', 535, 119, 44),
  text(590, 150, 'Private management API', 24, plum, true),
  text(540, 191, 'WhoIs identifies the Tailscale user.', 20, muted),
  text(540, 226, 'Perchkit checks publishing rights.', 20, muted),

  // One AWS role carries out the steps below, from left to right.
  path('M745 255v30H178v26m-7-9 7 9 7-9', teal, 3),
  text(759, 292, 'Gateway IAM role', 19, teal, true),

  box(30, 323, 288, 145),
  icon('files', 47, 337, 44),
  text(104, 369, 'S3', 24, plum, true),
  text(52, 406, 'Stage the files under', 20, muted),
  text(52, 434, 'a new release ID.', 20, muted),
  right(326, 396, 346, rust),

  box(356, 323, 288, 145),
  icon('api', 372, 337, 44),
  text(428, 369, 'Lambda', 24, plum, true),
  text(378, 406, 'Publish a version if', 20, muted),
  text(378, 434, 'the app has an API.', 20, muted),
  right(652, 396, 672, rust),

  box(682, 323, 288, 145, '#FFEAD9', '#E6A07D'),
  icon('data', 699, 337, 44),
  text(755, 369, 'DynamoDB', 24, plum, true),
  text(704, 406, 'Set the active release', 20, muted),
  text(704, 434, 'in the app registry.', 20, muted),

  path('M32 497H968', line, 1.5),
  text(32, 535, 'Next request', 20, teal, true),
  text(180, 535, 'The app node checks the registry and serves the selected version.', 20, muted),
])

function browser(x: number, y: number, height: number, hostname: string, color: string) {
  return [
    box(x, y, 450, height, white, line, 14),
    path(`M${x + 1} ${y + 14}q0-13 13-13h422q13 0 13 13v32h-448Z`, 'none', 0, color),
    ...[0, 1, 2].map(i => dot(x + 20 + i * 14, y + 24, 4, muted)),
    text(x + 72, y + 31, hostname, 20, plum, true, mono),
  ].join('\n')
}

save('visitors', 'What a hostname separates',
  'Two paths on the same hostname share a browser origin. Putting the dinner app on a different hostname separates the origins. DynamoDB permissions and the EC2 instance role are separate concerns.', 552, [
  text(32, 124, 'One shared origin', 24, rust, true),
  text(520, 124, 'Two separate origins', 24, teal, true),

  browser(30, 143, 221, 'apps.example.ts.net', '#FFE2CA'),
  icon('journal', 99, 216, 60),
  icon('invitation', 351, 216, 60),
  text(86, 306, '/blog/', 22, plum, true, mono),
  text(325, 306, '/dinner/', 22, plum, true, mono),
  right(171, 252, 342, rust),
  text(194, 236, 'API request', 20, rust, true),
  text(73, 339, 'Blog script', 20, muted),
  text(325, 339, 'Guest list', 20, muted),

  browser(518, 143, 102, 'apps.example.ts.net', '#FFE2CA'),
  icon('journal', 533, 195, 41),
  text(588, 223, '/blog/', 21, plum, true, mono),
  text(773, 223, 'Blog script', 20, muted),
  browser(518, 262, 102, 'events.example.ts.net', mint),
  icon('invitation', 533, 313, 41),
  text(588, 342, '/dinner/', 21, plum, true, mono),
  text(773, 342, 'Guest list', 20, muted),

  text(32, 400, 'A blog script can read the guest list', 21, plum),
  text(32, 429, 'when the organizer visits the blog.', 21, plum),
  text(520, 400, 'The browser blocks cross-origin reads', 21, plum),
  text(520, 429, 'by default. Apps still check permissions.', 21, plum),

  box(30, 457, 938, 75, plum, plum, 13),
  icon('lock', 53, 474, 40),
  text(111, 489, 'IAM limits each app’s data role to its own DynamoDB keys.', 20, white),
  text(111, 516, 'Nodes on the same EC2 host can still share the host’s AWS permissions.', 20, white),
])
