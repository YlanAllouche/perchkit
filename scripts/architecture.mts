// Run with Node 24 from the repository root. Coordinates are in SVG viewBox units.
import { readFileSync, writeFileSync } from 'node:fs'

const ink = '#532941', accent = '#963D2B', gray = '#694D5A'
// Inline the approved mark so the diagrams work as standalone images on GitHub.
const bird = readFileSync('favicon.svg', 'utf8').trim()
  .replace('width="64" height="64"', 'x="32" y="17" width="48" height="48"')
const icons = {
  page: '<rect x="2" y="4" width="32" height="26" rx="3"/><path d="M2 11H34M7 7.5h1m4 0h1M9 18h17M9 23h10"/>',
  cloud:
    '<path d="M11 28a8 8 0 1 1 0-16 10 10 0 0 1 19 3 7 7 0 0 1-2 13z"/><path d="M13 20h10m-4-4 4 4-4 4"/>',
  box: '<path d="M3 10 18 3l15 7v16l-15 7L3 26zM3 10l15 7 15-7m-15 7v16M11 6l15 7"/>',
  bucket:
    '<ellipse cx="18" cy="8" rx="14" ry="5"/><path d="M4 8l4 20q10 7 20 0l4-20M7 20q11 6 22 0"/>',
  lambda: '<path stroke-width="3" d="M8 5h7l11 25h6M4 30l10-17"/>',
  drive:
    '<ellipse cx="18" cy="8" rx="14" ry="5"/><path d="M4 8v19c0 7 28 7 28 0V8M4 17c0 7 28 7 28 0"/>',
};

const label = (x: number, y: number, text: string, size = 21, weight = 500, color = ink, anchor = 'start') =>
  `<text x="${x}" y="${y}" text-anchor="${anchor}" fill="${color}" font-size="${size}" font-weight="${weight}">${text}</text>`

function block(x: number, y: number, icon: keyof typeof icons, title: string, sub: string, tint = false) {
  return `<g transform="translate(${x} ${y})">
  <rect width="265" height="106" rx="13" stroke-width="2" stroke="${tint ? '#EB7353' : '#D8BFB9'}" fill="${tint ? '#FFE5CE' : 'white'}"/>
  <g transform="translate(16 34)" fill="none" stroke="${accent}" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">${icons[icon]}</g>
  ${label(66, 44, title, 25, 700)}
  ${label(66, 76, sub, 19, 400, gray)}
</g>`
}

const arrow = (path: string, x: number, y: number, text: string, anchor = 'middle') =>
  `<path d="${path}" stroke="${accent}" stroke-width="3" fill="none" marker-end="url(#end)"/>` +
  label(x, y, text, 19, 600, accent, anchor)

function save(file: string, width: number, height: number, title: string, body: string[]) {
  writeFileSync('docs/images/' + file + '.svg', `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" width="${width}" height="${height}" font-family="Arial, sans-serif">
<title>${title}</title>
<defs><marker id="end" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0L10 5L0 10Z" fill="${accent}"/></marker></defs>
<rect width="100%" height="100%" rx="16" fill="#FFF6ED"/>
${bird}
${body.join('\n')}
</svg>\n`)
}

save('overview', 1080, 380, 'A public site and its optional API', [
  label(89, 53, 'One URL for your site and API', 32, 700),
  block(32, 98, 'page', 'Browser', 'A visitor opens a link'),
  arrow('M297 151H402', 350, 134, 'HTTPS'),
  block(410, 98, 'cloud', 'CloudFront', 'Routes by path', true),
  arrow('M675 151H775', 725, 134, 'Files'),
  block(783, 98, 'bucket', 'S3', 'HTML, CSS, images'),
  arrow('M543 204V295H775', 666, 278, 'API requests'),
  block(783, 242, 'lambda', 'Lambda', 'Optional app code', true),
  label(32, 282, 'Static site only?', 24, 700),
  label(32, 317, 'No Lambda runs when a visitor opens a file.', 20, 400, gray),
])

save('architecture', 1420, 710, 'Public, invitation and tailnet request paths', [
  `<text x="89" y="52" fill="${ink}" font-family="system-ui, sans-serif" font-size="28" font-weight="800" letter-spacing="-0.04em">Perchkit on AWS</text>`,
  label(1385, 55, 'Request paths  ·  Shared gateway logic in Go', 22, 500, gray, 'end'),
  block(32, 104, 'page', 'Browser', 'Internet visitor'),
  arrow('M297 157H386', 342, 139, 'HTTPS'),
  block(394, 104, 'cloud', 'CloudFront', 'Shared address', true),
  arrow('M659 157H750', 705, 139, 'Files'),
  block(758, 104, 'bucket', 'S3', 'Public copies'),
  label(1121, 147, 'Public files', 24, 700),
  label(1121, 181, 'No Lambda invocation', 20, 400, gray),
  arrow('M526 210V314', 546, 272, 'APIs and invite links', 'start'),
  block(394, 322, 'cloud', 'API Gateway', 'HTTP API'),
  arrow('M659 375H750', 705, 357, 'Lambda'),
  block(758, 322, 'box', 'Go gateway', 'Check access', true),
  arrow('M1023 375H1113', 1068, 357, 'Read'),
  block(1121, 322, 'bucket', 'S3', 'Release files'),
  block(32, 540, 'page', 'Private visitor', 'Tailscale device'),
  arrow('M297 593H386', 342, 575, 'HTTPS'),
  block(394, 540, 'box', 'Private host', 'Tailscale WhoIs', true),
  arrow('M526 540V484H801V436', 642, 467, 'Local Go handler'),
  arrow('M890 428V532', 908, 495, 'Lookup', 'start'),
  block(758, 540, 'drive', 'DynamoDB', 'Apps, grants, events'),
  arrow('M979 428V458H1253V532', 1134, 488, 'Invoke for APIs'),
  block(1121, 540, 'lambda', 'App Lambda', 'Optional handler', true),
])

// Each row traces one input through the build or deployment step to its destination.
type Cell = [title: string, detail: string]
function trace(y: number, source: Cell, step: Cell, destination: Cell) {
  const cells = [source, step, destination].map(([title, detail], i) => {
    const x = 32 + i * 353
    return `<rect x="${x}" y="${y}" width="310" height="84" rx="12" fill="${i === 2 ? '#E0F0E9' : 'white'}"/>` +
      label(x + 16, y + 34, title, 23, 700, i === 2 ? '#235F59' : ink) +
      label(x + 16, y + 64, detail, 19, 400, gray)
  })
  return cells.join('') + [350, 703].map(x =>
    `<path d="M${x} ${y + 42}h26" stroke="${accent}" stroke-width="3" marker-end="url(#end)"/>`
  ).join('')
}

save('source-to-runtime', 1080, 1024, 'From source files to running code', [
  label(89, 53, 'From source files to running code', 32, 700),
  label(48, 105, 'Source', 22, 700, accent),
  label(401, 105, 'Build or deploy', 22, 700, accent),
  label(754, 105, 'Destination', 22, 700, '#235F59'),
  trace(125, ['Terraform · HCL', 'infra/terraform/*.tf'],
    ['terraform apply', 'Provision infrastructure'], ['AWS resources', 'Shared by your apps']),
  trace(219, ['Edge JavaScript', 'routing.js and navigation.js'],
    ['Terraform publishes', 'CloudFront Functions'], ['CloudFront edge', 'Routing and optional logs']),
  trace(313, ['Dashboard · React', 'TypeScript, TSX and CSS'],
    ['Vite builds web assets', 'Go embeds them in the CLI'], ['Operator’s browser', 'Local dashboard']),
  trace(407, ['CLI · Go', 'cmd/perchkit'],
    ['Compile with Go', 'Include the dashboard'], ['Operator’s machine', 'perchkit binary']),
  trace(501, ['Internet gateway · Go', 'cmd/gateway'],
    ['Go targets Linux ARM64', 'Zip the bootstrap binary'], ['Gateway Lambda', 'Internet APIs and invites']),
  trace(595, ['Private gateway · Go', 'cmd/tailnet'],
    ['Compile for the host', 'perchkit-tailnet binary'], ['Online Tailscale host', 'Private files and API calls']),
  trace(689, ['App frontend', 'HTML, CSS and JavaScript'],
    ['CLI uploads files', 'From your build output'], ['Visitor’s browser', 'Page and client scripts']),
  trace(783, ['App API · optional', 'api/index.ts or JavaScript'],
    ['esbuild bundles the API', 'CLI zips the resulting index.js'], ['App Lambda', 'Node.js runs the handler']),
  label(32, 919, 'Two different uses of TypeScript', 24, 700),
  label(32, 955, 'Dashboard code becomes browser JavaScript when you build the CLI.', 21, 400, gray),
  label(32, 986, 'An app’s API becomes server-side JavaScript when you deploy the app.', 21, 400, gray),
])
