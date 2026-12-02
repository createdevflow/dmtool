package services

import "testing"

func TestUniqueHostsCapsAndNormalizes(t *testing.T) {
	got := uniqueHosts([]string{"https://WWW.Example.com/path", "example.com", "news.site", " ", "news.site"}, 2)
	if len(got) != 2 || got[0] != "example.com" || got[1] != "news.site" {
		t.Fatalf("got %#v", got)
	}
}

func TestBacklinkAnalyticsHasAnyData(t *testing.T) {
	empty := BacklinkAnalyticsResult{}
	if empty.HasAnyData() {
		t.Fatal("empty must be false")
	}
	ok := BacklinkAnalyticsResult{SummaryOK: true}
	if !ok.HasAnyData() {
		t.Fatal("summary_ok should count")
	}
}
