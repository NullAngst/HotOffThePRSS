# OPML import and export.

import pytest

from prss.config.config_store import save_config, load_config
from prss.feeds.opml_export import export_opml
from prss.feeds.opml_import import parse_opml, import_feeds, OpmlError

READER_EXPORT = b"""<?xml version="1.0"?>
<opml version="1.0"><head><title>Reader</title></head><body>
  <outline text="Tech">
    <outline type="rss" text="Ars" xmlUrl="https://ars.test/feed"/>
    <outline type="rss" title="LWN" text="lwn" xmlUrl="https://lwn.test/rss"/>
  </outline>
  <outline type="rss" text="Bad" xmlUrl="javascript:alert(1)"/>
  <outline type="rss" text="Top" xmlUrl="https://top.test/rss"/>
</body></opml>"""


def test_round_trip_keeps_multi_source_feeds(data_dir):
    save_config({"FEEDS": [
        {"id": "a", "name": "Forum", "url": "https://f.test/1", "extra_urls": ["https://f.test/2"],
         "cookies": "secret=1", "webhooks": [{"type": "discord", "url": "https://discord.com/api/webhooks/1/tok"}]},
        {"id": "b", "name": "Blog & <News>", "url": "https://b.test/rss", "webhooks": []}]})
    data = export_opml(load_config())
    assert b"secret" not in data and b"tok" not in data
    assert parse_opml(data) == [{"name": "Forum", "urls": ["https://f.test/1", "https://f.test/2"]},
                                {"name": "Blog & <News>", "urls": ["https://b.test/rss"]}]


def test_reader_folders_flatten_and_bad_addresses_drop():
    assert [f["name"] for f in parse_opml(READER_EXPORT)] == ["Ars", "LWN", "Top"]


@pytest.mark.parametrize("data", [
    b"not xml",
    b"<html><body/></html>",
    b'<?xml version="1.0"?><!DOCTYPE x [<!ENTITY a "aaaa"><!ENTITY b "&a;&a;&a;">]><opml><body/></opml>',
    b'<?xml version="1.0"?><!DOCTYPE x [<!ENTITY e SYSTEM "file:///etc/passwd">]><opml><body>&e;</body></opml>',
])
def test_hostile_or_wrong_files_are_refused(data):
    with pytest.raises(OpmlError):
        parse_opml(data)


def test_import_skips_known_addresses_and_uses_defaults(data_dir):
    save_config({"FEEDS": [{"id": "x", "url": "https://lwn.test/rss", "webhooks": []}],
                 "ALERTS": {"default_after": 7200}})
    hook = {"type": "webhook", "label": "h", "url": "https://h.test/"}
    added, skipped = import_feeds(parse_opml(READER_EXPORT), [hook], 600, True)
    assert (added, skipped) == (2, 1)
    new = load_config()["FEEDS"][1:]
    assert [f["name"] for f in new] == ["Ars", "Top"]
    assert all(f["webhooks"] == [hook] and f["alert_after"] == 7200 and f["update_interval"] == 600 for f in new)
