# Changelog

All notable changes will be documented here.

## 0.1.1 - 2026-12-04

- Require Laravel Go v0.2.0 and use its lazy cache locks for crawls.

## 0.1.0 - 2026-12-03

- Initial Go port of Laravel Site Search using Laravel Go v0.1.0 and Crawler Go v0.1.0.
- Crawl multiple sites with robots.txt, content exclusions, replaceable profiles and queued or synchronous jobs.
- Search with SQLite FTS5, PostgreSQL text search, MySQL or MariaDB FULLTEXT, Meilisearch or an in-memory array driver.
- Customize configuration models through a Store, job types, HTML indexers, search drivers and domain events.
- Build replacement indexes before promotion and preserve the previous index when rebuilding fails.
- Include the PHP documentation hierarchy with Go examples and documented behavior differences.
