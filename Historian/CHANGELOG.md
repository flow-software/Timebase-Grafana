# Changelog

## 3.2.1 (2026-12-08)

- `INSTALL.md` no longer calls this a test build, and its Docker and settings notes match the current settings page.
- Built with Go 1.26.11 and golang.org/x/net 0.62.0, which fix three security advisories reported against the previous build (GO-2026-6859 in the Go standard library, GO-2026-6860 and GO-2026-6866 in x/net). No feature changes.

## 3.2.0 (2026-12-02)

- Historian dashboard variables. **Folders** lists the folders under a dataset or folder by name, such as every machine under CNC, and picks up new ones when the dashboard loads. **Tags** lists tags picked in the tree browser, shown by name with their ElementIds as values. Both can use other variables.
- Tree browser: a variable whose values are folders, such as `$machine` = CNC01, opens like a folder showing the tags of its current folder. A tag ticked there is saved as `CNC:$machine.FeedRate`, so one query follows the variable; no extra variable per tag is needed. Variables whose values are neither tags nor folders are no longer listed.
- Fix: a multi-value variable inside a tag name, such as `CNC:$machine.AlarmCode` with several machines picked, now gives one tag per value. Before, only a variable that was the whole tag name was split correctly.

## 3.1.0 (2026-12-01)

- Tree browser: the dashboard's variables are listed in a **Dashboard variables** section above the tags, each with its current values, and can be ticked like a tag, as in the Atlas data source. A ticked `$variable` reads every tag it holds when the query runs. The section follows the search box and is hidden while a field filter is set.

## 3.0.0 (2026-11-24)

Breaking: the plugin ID is now `flowsoftware-timebasehistorian-datasource` (was `flowsoftware-timebase-datasource`), so the ID says which Timebase product it reads. It installs as a new plugin: data sources, dashboards and alert rules made with 2.x have to be recreated or pointed at the new type, and the `allow_loading_unsigned_plugins` setting needs the new ID.

- Tree browser in the Timebase look, matching the Atlas data source: the Timebase logo in the title, ticked tags and folders highlighted in Timebase blue, field filter chips in Timebase blue, a line of help above the tree, and a footer with a **Clear** button.

## 2.1.0 (2026-10-22)

- Tree browser: field filters are kept when the browser is closed and reopened, and are shared by every query editor using the same data source, for the rest of the browser session. A kept filter on a field the tags no longer have is ignored rather than hiding every tag.

## 2.0.0 (2026-10-22)

Breaking: the plugin ID is now `flowsoftware-timebase-datasource` (was `flowsoftware-timebasei3x-datasource`), so it installs as a new plugin. Data sources, dashboards and alert rules made with 1.x have to be recreated or pointed at the new type, and the `allow_loading_unsigned_plugins` setting needs the new ID.

- The native Timebase API is the default for new data sources; i3X is marked as a preview while its responses are still being aligned with the i3X 1.0 spec.
- The tag list behind the query editor is cached for a minute, so a dashboard full of query editors reads the historian once.
- New icon, and screenshots for the plugin catalog.
- Go 1.26.10 and current Grafana plugin SDK and libraries; no known vulnerabilities (govulncheck).
- Licence: Apache-2.0 for the whole repository (the repository root had a template MIT file).

## 1.1.0 (2026-10-21)

- Tree browser: filter tags by their fields (the historian's tag metadata, such as Site or Area). Add a field from "Filter by a tag field", then pick values as chips, or from a drop-down when a field has many values. Values of one field match any, fields combine, and counts narrow as you pick. Filters only change what is listed; queries still read the tags you tick. Native Timebase API only.
- Tree browser: hovering a tag shows its fields.

## 1.0.0 (2026-10-09)

Initial release.

- Two APIs, chosen per data source: the native Timebase API, which adds units, descriptions and state labels, and the i3X standard API. Both use `dataset:tag` names, so queries survive a switch.
- History queries with one series per tag; a missing tag is a warning, not a failed query.
- Live streaming through Grafana Live for both APIs: panels backfill their time range, then append values as they arrive. One shared historian connection per tag, reconnected with backoff; i3X subscriptions are cleaned up.
- OAuth 2.0 client credentials against Timebase Pulse, with token caching, renewal before expiry, and one retry with a fresh token after a 401. A fixed bearer token is also supported.
- Grafana alerting support.
- Tag picker fed by `/objects`, custom ElementIds, and multi-value dashboard variables.
- Tree browser built from i3X parent links and dotted Timebase tag paths, with search, folder selection, and the historian's own health tags hidden unless asked for.
- Optional quality field, and an option to show non-Good samples as gaps.
