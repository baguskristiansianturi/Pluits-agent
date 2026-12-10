# Free content bridge: Blogger + WordPress to PLUITS

Import content exports locally without API keys, a hosted database, or third-party Go packages.

## Export your source content
- WordPress: Tools → Export → download the WXR XML. WordPress documents that WXR includes posts/pages and associated metadata; media files themselves may remain external references.
- Blogger: Settings → Manage blog → Back up content, then download the XML export (Atom format).

## Convert into PLUITS' own content manifest

```sh
cd node
go run ./cmd/content-import -input /path/to/export.xml -format auto -out ./content/imported
```

Use `-format wordpress` or `-format blogger` if automatic detection is ambiguous. Output is a JSON manifest of published posts/pages only. Draft/private WordPress items and non-post/page custom types are skipped. The importer does not upload or publish anything; review content rights, images, links, duplicate slugs, and factual accuracy before adding to the website.

## Why this matters
Blogger and WordPress become optional free content sources and migration tools. PLUITS owns the normalized manifest, storage format, processing code, and eventual static-site publishing pipeline. No scraping or account credentials are needed: the owner exports the XML and imports it locally.
