package sitesearch

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/str"
)

// DatabaseDriver uses SQLite FTS5, MySQL FULLTEXT or PostgreSQL text search.
// Connection selects a Laravel connection. Empty uses the default connection.
type DatabaseDriver struct{ Connection string }

func (d DatabaseDriver) context(ctx context.Context) context.Context {
	if d.Connection != "" {
		return db.Connection(ctx, d.Connection)
	}
	return ctx
}

func (d DatabaseDriver) CreateIndex(ctx context.Context, _ string) error {
	ctx = d.context(ctx)
	var statements []string
	switch db.From(ctx).Dialect() {
	case db.SQLite:
		statements = []string{
			`CREATE VIRTUAL TABLE IF NOT EXISTS site_search_documents_fts USING fts5(document_id UNINDEXED, index_name UNINDEXED, url, page_title, h1, entry, description, content='site_search_documents', content_rowid='id', tokenize='porter unicode61')`,
			`CREATE TRIGGER IF NOT EXISTS site_search_documents_ai AFTER INSERT ON site_search_documents BEGIN INSERT INTO site_search_documents_fts(rowid,document_id,index_name,url,page_title,h1,entry,description) VALUES(NEW.id,NEW.document_id,NEW.index_name,NEW.url,NEW.page_title,NEW.h1,NEW.entry,NEW.description); END`,
			`CREATE TRIGGER IF NOT EXISTS site_search_documents_ad AFTER DELETE ON site_search_documents BEGIN INSERT INTO site_search_documents_fts(site_search_documents_fts,rowid,document_id,index_name,url,page_title,h1,entry,description) VALUES('delete',OLD.id,OLD.document_id,OLD.index_name,OLD.url,OLD.page_title,OLD.h1,OLD.entry,OLD.description); END`,
			`CREATE TRIGGER IF NOT EXISTS site_search_documents_au AFTER UPDATE ON site_search_documents BEGIN INSERT INTO site_search_documents_fts(site_search_documents_fts,rowid,document_id,index_name,url,page_title,h1,entry,description) VALUES('delete',OLD.id,OLD.document_id,OLD.index_name,OLD.url,OLD.page_title,OLD.h1,OLD.entry,OLD.description); INSERT INTO site_search_documents_fts(rowid,document_id,index_name,url,page_title,h1,entry,description) VALUES(NEW.id,NEW.document_id,NEW.index_name,NEW.url,NEW.page_title,NEW.h1,NEW.entry,NEW.description); END`,
		}
	case db.MySQL, db.MariaDB:
		existing, err := db.Select[struct {
			KeyName string `db:"Key_name"`
		}](ctx, `SHOW INDEX FROM site_search_documents WHERE Key_name = 'site_search_documents_fulltext'`)
		if err != nil {
			return err
		}
		if len(existing) == 0 {
			statements = []string{`ALTER TABLE site_search_documents ADD FULLTEXT INDEX site_search_documents_fulltext (entry,page_title,h1,description,url)`}
		}
	case db.Postgres:
		statements = []string{`CREATE INDEX IF NOT EXISTS site_search_documents_fulltext ON site_search_documents USING gin ((` + postgresVector + `))`}
	default:
		return fmt.Errorf("site search: unsupported database %s", db.From(ctx).Dialect())
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

const postgresVector = `setweight(to_tsvector('english',coalesce(entry,'')),'A') || setweight(to_tsvector('english',coalesce(description,'')),'B') || setweight(to_tsvector('english',coalesce(page_title,'')),'C') || setweight(to_tsvector('english',coalesce(h1,'')),'C') || setweight(to_tsvector('english',coalesce(url,'')),'D')`

func (d DatabaseDriver) UpdateDocuments(ctx context.Context, name string, documents []Document) error {
	ctx = d.context(ctx)
	consolidated := []Document{}
	positions := map[string]int{}
	for _, document := range documents {
		if position, exists := positions[document.URL]; exists {
			current := &consolidated[position]
			if document.Entry != "" {
				current.Entry = strings.TrimSpace(current.Entry + "\n" + document.Entry)
			}
			if current.Anchor == "" {
				current.Anchor = document.Anchor
			}
		} else {
			positions[document.URL] = len(consolidated)
			consolidated = append(consolidated, document)
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, document := range consolidated {
			if document.ID == "" {
				document.ID = str.UUID7()
			}
			_, err := db.Table("site_search_documents").Upsert(ctx, []db.Values{{
				"index_name": name, "document_id": document.ID, "url": document.URL, "anchor": document.Anchor,
				"page_title": document.PageTitle, "h1": document.H1, "entry": document.Entry, "description": document.Description,
				"date_modified_timestamp": document.DateModifiedTimestamp, "extra": db.JSON[map[string]any]{V: document.Extra},
			}}, []string{"index_name", "document_id"}, []string{"url", "anchor", "page_title", "h1", "entry", "description", "date_modified_timestamp", "extra"})
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (d DatabaseDriver) DeleteIndex(ctx context.Context, name string) error {
	_, err := db.Table("site_search_documents").WhereEq("index_name", name).Delete(d.context(ctx))
	return err
}

type documentRow struct {
	DocumentID             string                  `db:"document_id"`
	URL                    string                  `db:"url"`
	Anchor                 string                  `db:"anchor"`
	PageTitle              string                  `db:"page_title"`
	H1                     string                  `db:"h1"`
	Entry                  string                  `db:"entry"`
	Description            string                  `db:"description"`
	DateModifiedTimestamp  *int64                  `db:"date_modified_timestamp"`
	Extra                  db.JSON[map[string]any] `db:"extra"`
	EntryHighlighted       string                  `db:"entry_highlighted"`
	DescriptionHighlighted string                  `db:"description_highlighted"`
}

var searchOperators = regexp.MustCompile(`["*():@+~<>\-]|\b(?i:OR|AND|NOT)\b`)

func (d DatabaseDriver) Search(ctx context.Context, name, query string, options SearchOptions) (Results, error) {
	started := time.Now()
	limit, offset, err := options.bounds()
	if err != nil {
		return Results{}, err
	}
	ctx = d.context(ctx)
	words := strings.Fields(searchOperators.ReplaceAllString(query, " "))
	result := Results{Hits: []Hit{}, Limit: limit, Offset: offset}
	if query != "" && len(words) == 0 {
		return result, nil
	}
	from, where, fields, order := "site_search_documents d", "d.index_name = ?", "d.*", "date_modified_timestamp DESC, d.id"
	args := []any{name}
	var selectArgs []any
	if len(words) > 0 {
		switch db.From(ctx).Dialect() {
		case db.SQLite:
			terms := make([]string, len(words))
			for i, word := range words {
				terms[i] = `"` + word + `"*`
			}
			from += " JOIN site_search_documents_fts ON site_search_documents_fts.rowid = d.id"
			where += " AND site_search_documents_fts MATCH ?"
			args = append(args, strings.Join(terms, " "))
			fields += `, snippet(site_search_documents_fts,5,'<em>','</em>','…',30) entry_highlighted, snippet(site_search_documents_fts,6,'<em>','</em>','…',30) description_highlighted`
			order = "bm25(site_search_documents_fts,0,0,1,2,1,5,3), d.id"
		case db.MySQL, db.MariaDB:
			terms := make([]string, len(words))
			for i, word := range words {
				terms[i] = word + "*"
			}
			where += ` AND MATCH(entry,page_title,h1,description,url) AGAINST(? IN BOOLEAN MODE)`
			args = append(args, strings.Join(terms, " "))
			fields += `, MATCH(entry,page_title,h1,description,url) AGAINST(? IN BOOLEAN MODE) relevance`
			selectArgs = append(selectArgs, strings.Join(terms, " "))
			order = "relevance DESC, d.id"
		case db.Postgres:
			terms := make([]string, len(words))
			for i, word := range words {
				terms[i] = "'" + strings.ReplaceAll(word, "'", "''") + "':*"
			}
			search := strings.Join(terms, " & ")
			where += " AND (" + postgresVector + ") @@ to_tsquery('english', ?)"
			args = append(args, search)
			fields += ", ts_rank((" + postgresVector + "),to_tsquery('english',?)) relevance, ts_headline('english',entry,to_tsquery('english',?),'StartSel=<em>,StopSel=</em>,MaxFragments=1,MaxWords=50,MinWords=20') entry_highlighted, ts_headline('english',description,to_tsquery('english',?),'StartSel=<em>,StopSel=</em>,MaxFragments=1,MaxWords=50,MinWords=20') description_highlighted"
			selectArgs = append(selectArgs, search, search, search)
			order = "relevance DESC, d.id"
		default:
			return Results{}, fmt.Errorf("site search: unsupported database %s", db.From(ctx).Dialect())
		}
	}
	total, err := db.SelectOne[int](ctx, "SELECT count(*) FROM "+from+" WHERE "+where, args...)
	if err != nil {
		return Results{}, err
	}
	selectArgs = append(selectArgs, args...)
	rows, err := db.Select[documentRow](ctx, "SELECT "+fields+" FROM "+from+" WHERE "+where+" ORDER BY "+order+" LIMIT ? OFFSET ?", append(selectArgs, limit, offset)...)
	if err != nil {
		return Results{}, err
	}
	for _, row := range rows {
		if len(words) > 0 && (db.From(ctx).Dialect() == db.MySQL || db.From(ctx).Dialect() == db.MariaDB) {
			quoted := make([]string, len(words))
			for i, word := range words {
				quoted[i] = regexp.QuoteMeta(word)
			}
			pattern := regexp.MustCompile(`(?i)\b(?:` + strings.Join(quoted, "|") + `)\w*`)
			row.EntryHighlighted = pattern.ReplaceAllString(row.Entry, "<em>$0</em>")
			row.DescriptionHighlighted = pattern.ReplaceAllString(row.Description, "<em>$0</em>")
		}
		result.Hits = append(result.Hits, Hit{Document: Document{ID: row.DocumentID, URL: row.URL, Anchor: row.Anchor, PageTitle: row.PageTitle, H1: row.H1, Entry: row.Entry, Description: row.Description, DateModifiedTimestamp: row.DateModifiedTimestamp, Extra: row.Extra.V}, Formatted: map[string]any{"entry": row.EntryHighlighted, "description": row.DescriptionHighlighted}})
	}
	result.TotalCount, result.ProcessingTimeInMs = total, time.Since(started).Milliseconds()
	return result, nil
}

func (d DatabaseDriver) AllIndexNames(ctx context.Context) ([]string, error) {
	return db.Table("site_search_documents").Distinct().OrderBy("index_name").Pluck[string](d.context(ctx), "index_name")
}
func (d DatabaseDriver) DocumentCount(ctx context.Context, name string) (int, error) {
	count, err := db.Table("site_search_documents").WhereEq("index_name", name).Count(d.context(ctx))
	return int(count), err
}
func (d DatabaseDriver) IsProcessing(ctx context.Context, _ string) (bool, error) {
	return false, ctx.Err()
}
func (d DatabaseDriver) FinalizeIndex(ctx context.Context, _ string) error { return ctx.Err() }
