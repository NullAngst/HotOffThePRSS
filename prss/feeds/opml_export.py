# Exporting the feed list as OPML 2.0, the format every feed reader imports.
#
# A feed with one source is one outline. A feed with several sources is an
# outline holding one child per source, marked prssFeed="1" so importing it
# here rebuilds one feed; other readers see a folder of feeds. Destinations,
# cookies and other secrets are never written.

import time
import xml.etree.ElementTree as ET
from email.utils import formatdate

from prss.config.feed_lookup import feed_urls

OPML_TITLE = "Hot Off The PRSS feeds"


def export_opml(cfg):
    root = ET.Element("opml", version="2.0")
    head = ET.SubElement(root, "head")
    ET.SubElement(head, "title").text = OPML_TITLE
    ET.SubElement(head, "dateCreated").text = formatdate(time.time(), usegmt=True)
    body = ET.SubElement(root, "body")
    for f in cfg["FEEDS"]:
        urls = feed_urls(f)
        if len(urls) == 1:
            ET.SubElement(body, "outline", type="rss", text=f["name"], title=f["name"], xmlUrl=urls[0])
            continue
        group = ET.SubElement(body, "outline", text=f["name"], title=f["name"], prssFeed="1")
        for u in urls:
            ET.SubElement(group, "outline", type="rss", text=f["name"], title=f["name"], xmlUrl=u)
    ET.indent(root)
    return ET.tostring(root, encoding="utf-8", xml_declaration=True)
