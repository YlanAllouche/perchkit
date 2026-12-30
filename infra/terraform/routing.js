// The S3 bucket policy grants this distribution access only to public/*.
function handler(event) {
    var request = event.request;
    var path = request.uri;
    if (!/^\/[a-z0-9][a-z0-9-]*(\/|$)/.test(path) || /(%2e|%2f|%5c|\\|\/\.\.?\/)/i.test(path)) {
        return {statusCode: 404, statusDescription: 'Not Found'};
    }
    if (/^\/[^/]+$/.test(path)) {
        return {statusCode: 308, headers: {location: {value: path + '/'}}};
    }
    request.uri = '/public' + path + (path.endsWith('/') ? 'index.html' : '');
    return request;
}
