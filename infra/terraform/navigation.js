// Emit a small allowlisted record for successful static HTML responses.
// CloudFront appends its own request ID. Never include IP, URI, cookies or raw UA.
function handler(event) {
    var response = event.response;
    var request = event.request;
    var headers = response.headers;
    var type = headers['content-type'];
    var app = headers['x-amz-meta-perchkit-app'];
    var version = headers['x-amz-meta-perchkit-version'];
    if (request.method !== 'GET' || !type || !type.value.startsWith('text/html') ||
        !app || !version || !/^[a-z0-9-]{1,50}$/.test(app.value) ||
        !/^[A-Z0-9-]{1,64}$/.test(version.value)) return response;

    var ua = (request.headers['user-agent'] || {}).value || '';
    var os = ua.match(/iPhone|iPad|Android|Windows|Macintosh|Linux/);
    var browser = ua.match(/Edg\//) || ua.match(/Firefox\/|Chrome\/|Safari\/|curl\//);
    console.log('PK_NAV ' + JSON.stringify({
        slug: app.value, version: version.value, status: response.statusCode,
        os: os ? os[0] : '', browser: browser ? browser[0].slice(0, -1) : ''
    }));
    return response;
}
