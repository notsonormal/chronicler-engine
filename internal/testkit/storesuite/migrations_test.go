package storesuite

import "testing"

func TestTxKeywordRe(t *testing.T) {
	t.Parallel()

	reject := []string{
		"BEGIN; CREATE TABLE t(a INT); COMMIT;",
		"CREATE TABLE t(a INT);\nBEGIN IMMEDIATE;\nINSERT INTO t VALUES(1);\nCOMMIT TRANSACTION;",
		"BEGIN TRANSACTION;",
		"begin exclusive",
		"CREATE TABLE t(a INT); COMMIT",
	}
	for _, sql := range reject {
		if !txKeywordRe.MatchString(sql) {
			t.Errorf("expected txKeywordRe to match %q", sql)
		}
	}

	allow := []string{
		"CREATE TABLE t(a INT);",
		"CREATE TRIGGER tr BEFORE INSERT ON t WHEN NEW.a < 0 BEGIN SELECT RAISE(ABORT, 'neg'); END;",
		"CREATE TRIGGER tr BEFORE INSERT ON t\nBEGIN\n  SELECT RAISE(ABORT, 'bad');\nEND;",
	}
	for _, sql := range allow {
		if txKeywordRe.MatchString(sql) {
			t.Errorf("expected txKeywordRe not to match %q", sql)
		}
	}
}

func TestStripSQLComments(t *testing.T) {
	t.Parallel()

	allow := []string{
		"/* BEGIN; */ CREATE TABLE t(a INT);",
		"CREATE TABLE t(a INT); /*\nCOMMIT;\nBEGIN IMMEDIATE;\n*/",
		"CREATE TABLE t(a TEXT DEFAULT '-- BEGIN; /* COMMIT; */');",
		"CREATE/*comment*/TABLE t(a INT); -- BEGIN;",
	}
	for _, sql := range allow {
		stripped := stripSQLComments(sql)
		if txKeywordRe.MatchString(stripped) {
			t.Errorf("expected stripped %q -> %q not to match txKeywordRe", sql, stripped)
		}
	}

	reject := []string{
		"BEGIN /* comment */;",
		"/* header */\nCOMMIT TRANSACTION;",
	}
	for _, sql := range reject {
		stripped := stripSQLComments(sql)
		if !txKeywordRe.MatchString(stripped) {
			t.Errorf("expected stripped %q -> %q to match txKeywordRe", sql, stripped)
		}
	}
}
