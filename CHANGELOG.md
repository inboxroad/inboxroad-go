# Changelog

## Unreleased

- Added v1 bounce and complaint retrieval.
- Added v2 contact list and contact listing and creation, and read-only template and template usage access.
- The default authentication header is now `X-API-Key`. To keep using the legacy header, call `SetAuthScheme("Basic")` on your HTTP client options.
