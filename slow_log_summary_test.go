package main

import (
	"reflect"
	"testing"
)

func TestParsePtQueryDigestReport_SkipsShortProfileLines(t *testing.T) {
	// Includes a short "# " line inside # Profile (length 2 after whitespace split),
	// which previously caused: panic: runtime error: index out of range [2] with length 2
	report := `# Overall: 2 total, 1 unique, 0.00 QPS, 0.00x concurrency
# Time range: 2023-11-26T00:00:01 to 2023-11-27T00:00:01
# Profile
# Rank Query ID           Response time Calls R/Call V/M   Item
# ==== ================== ============= ===== ====== ===== ============
#    1 0xABCDEF1234567890 12.3456 100.0%    10 1.2346  0.01 SELECT users
# 
# MISC 0xMISC             0.0000   0.0%     0 0.0000   0.0 <0 ITEMS>

# Query 1: 0.01 QPS, 0.01x concurrency, ID 0xABCDEF1234567890 at byte 123
# Scores: V/M is 0.01
# Time range: 2023-11-26T00:00:01 to 2023-11-27T00:00:01
# Attribute    pct   total     min     max     avg     95%  stddev  median
# ============ === ======= ======= ======= ======= ======= ======= =======
# Exec time     99     12s      1s      2s   1.23s      2s   100ms   1.20s
# Lock time      0     1ms     0us   500us   100us   200us    50us   100us
# Rows sent      0      10       1       1       1       1       0       1
# Rows examine   0     100      10      10      10      10       0      10
# Databases    app_db
SELECT * FROM users WHERE id = 1\G
`

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("parsePtQueryDigestReport panicked: %v", r)
		}
	}()

	res := parsePtQueryDigestReport(report, "slow.log", "2023-11-27 00:00:00")
	if got := res["timeRangeStart"]; got != "2023-11-26 00:00:01" {
		t.Fatalf("unexpected timeRangeStart: %v", got)
	}
	if got := res["timeRangeEnd"]; got != "2023-11-27 00:00:01" {
		t.Fatalf("unexpected timeRangeEnd: %v", got)
	}
	summaryVal := reflect.ValueOf(res["slowLogSummary"])
	if summaryVal.Len() != 1 {
		t.Fatalf("expected 1 slowLogSummary entry, got %d", summaryVal.Len())
	}
	first := summaryVal.Index(0)
	if got := first.FieldByName("Rank").String(); got != "1" {
		t.Fatalf("expected Rank=1, got %q", got)
	}
	if got := first.FieldByName("Digest").String(); got != "0xABCDEF1234567890" {
		t.Fatalf("expected Digest=0xABCDEF1234567890, got %q", got)
	}
	if got := first.FieldByName("Database").String(); got != "app_db" {
		t.Fatalf("expected Database=app_db, got %q", got)
	}
}
