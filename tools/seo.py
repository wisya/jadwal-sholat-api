"""Run with --write after editing seo.json, without arguments to verify."""
import argparse
import json
import re
from html import escape
from pathlib import Path

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--write', action='store_true')
write = parser.parse_args().write
root = Path(__file__).resolve().parents[1]
config = json.loads((root / 'seo.json').read_text())
base = config['origin']
assets = root / config['assets']
if not re.fullmatch(r'https://[a-z0-9.-]+', base):
    raise SystemExit('Invalid HTTPS origin')
if not (assets / 'preview.jpg').read_bytes().startswith(b'\xff\xd8'):
    raise SystemExit('Missing JPEG preview')


def emit(path, expected):
    if write:
        path.write_text(expected)
    elif not path.exists() or path.read_text() != expected:
        raise SystemExit(f'{path} differs. Run python3 tools/seo.py --write')


urls = []
for page in config['pages']:
    url = base + page['path']
    urls.append(url)
    title, desc = page['title'], page['description']
    if not title or not desc or not url.startswith(base + '/'):
        raise SystemExit('Invalid page metadata')
    schema = {'@context': 'https://schema.org', '@type': page['type'],
              'name': title, 'url': url, 'inLanguage': 'id-ID', 'description': desc,
              'image': base + '/preview.jpg'}
    tags = ['<!-- SEO -->', f'<title>{escape(title)}</title>',
            f'<link rel="canonical" href="{url}">',
            '<meta name="robots" content="index,follow,max-image-preview:large">']
    fields = {'description': desc, 'og:type': 'website', 'og:locale': 'id_ID',
              'og:site_name': config['brand'], 'og:url': url,
              'og:title': title, 'og:description': desc, 'og:image': schema['image'],
              'og:image:alt': config['brand'], 'twitter:card': 'summary_large_image',
              'twitter:title': title, 'twitter:description': desc, 'twitter:image': schema['image']}
    for key, value in fields.items():
        attr = 'property' if key.startswith('og:') else 'name'
        tags.append(f'<meta {attr}="{key}" content="{escape(value)}">')
    data = json.dumps(schema, ensure_ascii=False).replace('<', r'\u003c')
    tags.extend([f'<script type="application/ld+json">{data}</script>', '<!-- /SEO -->'])
    path = root / page['file']
    html = path.read_text()
    updated, count = re.subn('<!-- SEO -->.*?<!-- /SEO -->', lambda m: '\n'.join(tags), html, flags=re.S)
    if count != 1 or updated.count('<title>') != 1 or updated.count('rel="canonical"') != 1 or 'noindex' in updated:
        raise SystemExit(f'Check head of {path}')
    emit(path, updated)

emit(assets / 'robots.txt', f'User-agent: *\nAllow: /\nSitemap: {base}/sitemap.xml\n')
entries = ''.join(f'  <url><loc>{escape(url)}</loc></url>\n' for url in urls)
emit(assets / 'sitemap.xml', '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n'
     + entries + '</urlset>\n')
print('SEO OK', *urls)
