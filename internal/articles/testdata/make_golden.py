# Writes feeds/*.xml and expected.json: what the last Python release
# (feedparser plus its own id, alias and cleanup code) made of each feed.
# The Go tests must make the same of them, or articles would be posted twice
# after the switch.
#
#   python3 make_golden.py /path/to/python/checkout
import json
import os
import sys

sys.path.insert(0, sys.argv[1])
import feedparser  # noqa: E402
from prss.articles.entry_identity import entry_id, entry_aliases  # noqa: E402
from prss.articles.entry_time import entry_time  # noqa: E402
from prss.articles.article_build import build_article  # noqa: E402
from prss.articles.text_clean import clean_text  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
FEEDS = {}

FEEDS["rss2_guid_not_permalink.xml"] = ("application/rss+xml", """<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/"><channel><title>Example News</title>
<item><title>First &amp; foremost</title><link>https://news.example/a/1</link><guid isPermaLink="false">post-1</guid>
<pubDate>Sat, 19 Dec 2026 10:00:00 +0000</pubDate><description>&lt;p&gt;Hello &lt;b&gt;world&lt;/b&gt;&lt;/p&gt;</description>
<media:thumbnail url="https://news.example/t/1.jpg"/></item>
<item><title>Second</title><link>https://news.example/a/2</link><guid isPermaLink="false">post-2</guid>
<pubDate>Sat, 19 Dec 2026 09:00:00 GMT</pubDate></item></channel></rss>""")

FEEDS["rss2_guid_permalink.xml"] = ("application/rss+xml", """<?xml version="1.0"?>
<rss version="2.0"><channel><title>Blog</title>
<item><title>Permalink guid</title><guid>https://blog.example/p/1</guid><pubDate>Fri, 18 Dec 2026 22:30:00 EST</pubDate></item>
<item><title>Both</title><guid>https://blog.example/p/2</guid><link>https://blog.example/p/2?from=rss</link></item>
</channel></rss>""")

FEEDS["rss2_no_guid_tracking.xml"] = ("text/xml", """<?xml version="1.0"?>
<rss version="2.0" xmlns:dc="http://purl.org/dc/elements/1.1/"><channel><title>T</title>
<item><title>Story with tracking</title><link>https://www.site.example/story/?utm_source=rss&amp;utm_medium=feed&amp;id=7</link>
<dc:date>2026-12-19T08:15:00Z</dc:date></item>
<item><title>Undated story</title><link>http://site.example:8080/x/y/</link></item>
<item><title>  Title only  </title></item>
</channel></rss>""")

FEEDS["atom10_full.xml"] = ("application/atom+xml", """<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom"><title type="text">Atom Example</title>
<entry><title type="html">Atom &lt;em&gt;entry&lt;/em&gt;</title><id>tag:example.org,2026:1</id>
<link rel="alternate" type="text/html" href="https://example.org/1"/><link rel="enclosure" type="image/png" href="https://example.org/1.png"/>
<updated>2026-12-19T10:30:00+01:00</updated><published>2026-12-19T09:30:00+01:00</published>
<summary type="html">&lt;p&gt;Summary &amp;amp; more&lt;/p&gt;</summary>
<content type="xhtml"><div xmlns="http://www.w3.org/1999/xhtml"><p>Full <a href="https://example.org">content</a></p></div></content></entry>
<entry><title type="xhtml"><div xmlns="http://www.w3.org/1999/xhtml">XHTML <b>title</b></div></title>
<id>urn:uuid:60a76c80-d399-11d9-b93C-0003939e0af6</id><updated>2026-12-18T10:30:00Z</updated>
<content type="html">&lt;p&gt;Only content&lt;/p&gt;</content></entry>
</feed>""")

FEEDS["atom_xml_base.xml"] = ("application/atom+xml", """<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xml:base="https://base.example/blog/"><title>Base</title>
<entry><title>Relative link</title><id>urn:x:1</id><link href="posts/1.html"/><updated>2026-12-19T00:00:00Z</updated></entry>
<entry xml:base="/other/"><title>No id</title><link href="2.html"/><updated>2026-12-19T00:00:01Z</updated></entry>
</feed>""")

FEEDS["rdf_rss10.xml"] = ("application/rdf+xml", """<?xml version="1.0"?>
<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns="http://purl.org/rss/1.0/" xmlns:dc="http://purl.org/dc/elements/1.1/">
<channel rdf:about="https://rdf.example/"><title>RDF</title><link>https://rdf.example/</link></channel>
<item rdf:about="https://rdf.example/item/1"><title>RDF one</title><link>https://rdf.example/item/1</link><dc:date>2026-12-19T07:00:00+00:00</dc:date></item>
<item rdf:about="https://rdf.example/item/2"><title>RDF two</title><link>https://rdf.example/item/2?x=1</link><description>Plain &lt; text</description></item>
</rdf:RDF>""")

FEEDS["wordpress.xml"] = ("application/rss+xml; charset=UTF-8", """<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"
	xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:wfw="http://wellformedweb.org/CommentAPI/"
	xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:atom="http://www.w3.org/2005/Atom" xmlns:slash="http://purl.org/rss/1.0/modules/slash/">
<channel><title>WP Site</title><atom:link href="https://wp.example/feed/" rel="self" type="application/rss+xml" />
<link>https://wp.example</link>
<item><title>Hello world!</title><link>https://wp.example/2026/12/hello-world/</link>
<comments>https://wp.example/2026/12/hello-world/#respond</comments><dc:creator><![CDATA[admin]]></dc:creator>
<pubDate>Sat, 19 Dec 2026 11:11:11 +0000</pubDate><category><![CDATA[Uncategorized]]></category>
<guid isPermaLink="false">https://wp.example/?p=1</guid>
<description><![CDATA[Welcome to WordPress. This is your first post. Edit or delete it, then start writing! [&#8230;]]]></description>
<content:encoded><![CDATA[<p>Welcome to <strong>WordPress</strong>.</p><script>alert(1)</script>]]></content:encoded>
<slash:comments>1</slash:comments></item></channel></rss>""")

FEEDS["youtube.xml"] = ("application/atom+xml; charset=UTF-8", """<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns:yt="http://www.youtube.com/xml/schemas/2015" xmlns:media="http://search.yahoo.com/mrss/" xmlns="http://www.w3.org/2005/Atom">
<title>Channel</title>
<entry><id>yt:video:abc123XYZ</id><yt:videoId>abc123XYZ</yt:videoId><title>Video &amp; title</title>
<link rel="alternate" href="https://www.youtube.com/watch?v=abc123XYZ"/><published>2026-12-19T12:00:05+00:00</published>
<updated>2026-12-19T12:30:00+00:00</updated>
<media:group><media:title>Video &amp; title</media:title><media:content url="https://www.youtube.com/v/abc123XYZ?version=3" type="application/x-shockwave-flash" width="640" height="390"/>
<media:thumbnail url="https://i2.ytimg.com/vi/abc123XYZ/hqdefault.jpg" width="480" height="360"/>
<media:description>Line one
Line two</media:description></media:group></entry></feed>""")

FEEDS["reddit.xml"] = ("application/atom+xml; charset=UTF-8", """<?xml version="1.0" encoding="UTF-8"?><feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/">
<category term="linux" label="r/linux"/><updated>2026-12-19T12:00:00+00:00</updated><title>linux</title>
<entry><author><name>/u/someone</name></author><category term="linux" label="r/linux"/>
<content type="html">&lt;!-- SC_OFF --&gt;&lt;div class="md"&gt;&lt;p&gt;Text post&lt;/p&gt;&lt;/div&gt;&lt;!-- SC_ON --&gt; submitted by &lt;a href="https://www.reddit.com/user/someone"&gt; /u/someone &lt;/a&gt;</content>
<id>t3_1abcde</id><media:thumbnail url="https://b.thumbs.redditmedia.com/x.jpg" />
<link href="https://www.reddit.com/r/linux/comments/1abcde/a_post/" /><updated>2026-12-19T11:59:00+00:00</updated>
<published>2026-12-19T11:58:00+00:00</published><title>A post about [Linux] *things*</title></entry></feed>""")

FEEDS["xenforo.xml"] = ("application/rss+xml", """<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:slash="http://purl.org/rss/1.0/modules/slash/">
<channel><title>Forum - Latest threads</title><link>https://forum.example/</link>
<item><title>Thread title with "quotes"</title><pubDate>Sat, 19 Dec 2026 13:14:15 +0000</pubDate>
<link>https://forum.example/threads/thread-title.12345/</link><guid isPermaLink="false">12345</guid><author>invalid@example.com (Member)</author>
<category domain="https://forum.example/forums/general.2/"><![CDATA[General]]></category><dc:creator>Member</dc:creator>
<content:encoded><![CDATA[<div class="bbWrapper">Post body<br /><br />Second line</div><br /><a href="https://forum.example/threads/thread-title.12345/">Read more</a>]]></content:encoded>
<slash:comments>3</slash:comments></item></channel></rss>""")

FEEDS["latin1_declared.xml"] = ("text/xml", """<?xml version="1.0" encoding="ISO-8859-1"?>
<rss version="2.0"><channel><title>Caf\xe9</title><item><title>R\xe9sum\xe9 na\xefve</title><link>https://latin.example/1</link>
<guid isPermaLink="false">l1</guid><description>Gr\xfc\xdfe</description></item></channel></rss>""".encode("latin-1"))

FEEDS["cp1252_declared.xml"] = ("application/xml", """<?xml version="1.0" encoding="windows-1252"?>
<rss version="2.0"><channel><title>Quotes</title><item><title>\u201cSmart\u201d quotes \u2013 dash \u20ac5</title>
<link>https://cp.example/1</link></item></channel></rss>""".encode("cp1252"))

FEEDS["html_entities.xml"] = ("application/rss+xml", """<?xml version="1.0"?>
<rss version="2.0"><channel><title>Entities&nbsp;here</title>
<item><title>Caf&eacute; &mdash; menu&nbsp;2026</title><link>https://ent.example/1?a=1&b=2</link><description>A&nbsp;B &copy;</description></item>
</channel></rss>""")

FEEDS["control_chars.xml"] = ("application/rss+xml", "<?xml version=\"1.0\"?>\n<rss version=\"2.0\"><channel><title>C</title><item><title>Bad\x0b char\x01s</title><guid isPermaLink=\"false\">c1</guid></item></channel></rss>")

FEEDS["podcast.xml"] = ("application/rss+xml", """<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>Podcast</title>
<item><title>Episode 12</title><enclosure url="https://pod.example/12.mp3" length="123" type="audio/mpeg"/>
<guid>https://pod.example/12</guid><pubDate>Thu, 17 Dec 2026 05:00:00 PST</pubDate><itunes:subtitle>Short subtitle</itunes:subtitle>
<itunes:image href="https://pod.example/12.jpg"/></item>
<item><title>Episode 13</title><enclosure url="https://pod.example/13.jpg" type="image/jpeg"/><guid>https://pod.example/13</guid>
<itunes:summary>Summary wins</itunes:summary><itunes:subtitle>Not this</itunes:subtitle></item></channel></rss>""")

FEEDS["odd_dates.xml"] = ("application/rss+xml", """<?xml version="1.0"?>
<rss version="2.0"><channel><title>Dates</title>
<item><title>Space separated</title><guid isPermaLink="false">d1</guid><pubDate>2026-12-19 10:00:00</pubDate></item>
<item><title>No weekday EST</title><guid isPermaLink="false">d2</guid><pubDate>19 Dec 2026 10:00 EST</pubDate></item>
<item><title>Two digit year</title><guid isPermaLink="false">d3</guid><pubDate>Sat, 19 Dec 26 10:00:00 GMT</pubDate></item>
<item><title>Fraction and offset</title><guid isPermaLink="false">d4</guid><pubDate>2026-12-19T10:00:00.123+05:30</pubDate></item>
<item><title>Asctime</title><guid isPermaLink="false">d5</guid><pubDate>Sat Dec 19 10:00:00 2026</pubDate></item>
<item><title>GMT offset</title><guid isPermaLink="false">d6</guid><pubDate>Sat, 19 Dec 2026 10:00:00 GMT+02:00</pubDate></item>
<item><title>Garbage</title><guid isPermaLink="false">d7</guid><pubDate>yesterday-ish</pubDate></item>
<item><title>Day month swapped</title><guid isPermaLink="false">d8</guid><pubDate>Sat, Dec 19 2026 10:00:00 +0100</pubDate></item>
</channel></rss>""")

FEEDS["mastodon.xml"] = ("application/rss+xml; charset=utf-8", """<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:webfeeds="http://webfeeds.org/rss/1.0" xmlns:media="http://search.yahoo.com/mrss/"><channel><title>Someone</title>
<item><guid isPermaLink="true">https://mastodon.example/@someone/111</guid><link>https://mastodon.example/@someone/111</link>
<pubDate>Sat, 19 Dec 2026 14:00:00 +0000</pubDate><description>&lt;p&gt;A toot with &lt;a href="https://x.example"&gt;a link&lt;/a&gt; and #hashtag&lt;/p&gt;</description>
<media:content url="https://files.mastodon.example/a.png" type="image/png" fileSize="1000" medium="image"/></item></channel></rss>""")

FEEDS["github_releases.xml"] = ("application/atom+xml; charset=utf-8", """<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/" xml:lang="en-US">
<id>tag:github.com,2008:https://github.com/owner/repo/releases</id><title>Release notes from repo</title>
<entry><id>tag:github.com,2008:Repository/1/v1.6.0</id><updated>2026-12-19T15:00:00Z</updated>
<link rel="alternate" type="text/html" href="https://github.com/owner/repo/releases/tag/v1.6.0"/><title>v1.6.0</title>
<content type="html">&lt;h2&gt;Changes&lt;/h2&gt;&lt;ul&gt;&lt;li&gt;Thing&lt;/li&gt;&lt;/ul&gt;</content>
<author><name>owner</name></author><media:thumbnail height="30" width="30" url="https://avatars.githubusercontent.com/u/1?s=60&amp;v=4"/></entry></feed>""")

FEEDS["bom_utf8.xml"] = ("application/xml", b"\xef\xbb\xbf" + """<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0"><channel><title>BOM</title><item><title>\u00dcber BOM</title><guid isPermaLink="false">b1</guid></item></channel></rss>""".encode())

FEEDS["utf16.xml"] = ("application/xml", """<?xml version="1.0" encoding="utf-16"?>
<rss version="2.0"><channel><title>UTF16</title><item><title>\u65e5\u672c\u8a9e title</title><guid isPermaLink="false">u1</guid></item></channel></rss>""".encode("utf-16"))

FEEDS["multiple_links.xml"] = ("application/rss+xml", """<?xml version="1.0"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom"><channel><title>Links</title>
<item><title>Two links</title><link>https://first.example/</link><link>https://second.example/</link></item>
<item><title>Atom alternate in RSS</title><atom:link rel="alternate" href="https://alt.example/1"/><link>https://plain.example/1</link></item>
<item><title>Empty guid</title><guid></guid><link>https://empty-guid.example/</link></item>
</channel></rss>""")

FEEDS["mojibake.xml"] = ("application/rss+xml; charset=utf-8", """<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0"><channel><title>M</title><item><title>Caf\u00c3\u00a9 already double</title><guid isPermaLink="false">m1</guid></item></channel></rss>""".encode())

FEEDS["not_a_feed.html"] = ("text/html; charset=utf-8", """<!DOCTYPE html><html><head><title>Login</title></head>
<body><form><input type="password" name="p"></form></body></html>""")

expected = {}
for name, (ctype, body) in FEEDS.items():
    data = body if isinstance(body, bytes) else body.encode("utf-8")
    with open(os.path.join(HERE, "feeds", name), "wb") as f:
        f.write(data)
    p = feedparser.parse(data, response_headers={"content-type": ctype})
    out = {"content_type": ctype, "is_feed": bool(p.entries or p.get("version")),
           "title": clean_text(p.feed.get("title"), 120), "entries": []}
    for e in p.entries:
        pub = entry_time(e)
        a = build_article({"name": "Feed"}, e, pub)
        out["entries"].append({"aid": entry_id(e) or "", "aliases": entry_aliases(e, pub), "title": a["title"],
                               "link": a["link"] or "", "summary": a["summary"], "image": a["image"] or "",
                               "published": int(pub or 0)})
    expected[name] = out
with open(os.path.join(HERE, "expected.json"), "w") as f:
    json.dump(expected, f, indent=1, ensure_ascii=False, sort_keys=True)
print(len(expected), "feeds")
