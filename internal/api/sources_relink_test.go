package api

import (
	"path/filepath"
	"testing"

	"streamliner/internal/database"
	"streamliner/internal/m3u"
	"streamliner/internal/models"
)

func TestReplaceSourceStreamsRelinksChannels(t *testing.T) {
	db, err := database.Init(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	h := &Handler{db: db}

	src := models.Source{Name: "s", URL: "http://x"}
	db.Create(&src)
	h.importStreams(src.ID, []m3u.Entry{
		{Name: "A", URL: "http://a", TvgID: "a.id"},
		{Name: "B", URL: "http://b", TvgID: "b.id"},
		{Name: "C", URL: "http://c"},
		{Name: "D", URL: "http://d"},
	})
	var old []models.Stream
	db.Order("id").Find(&old)
	chans := make([]models.Channel, 4)
	for i := range chans {
		id := old[i].ID
		chans[i] = models.Channel{Name: old[i].Name, StreamID: &id}
		db.Create(&chans[i])
	}

	// A: same URL. B: URL changed, same tvg-id. C: URL changed, same name. D: gone.
	h.replaceSourceStreams(src.ID, []m3u.Entry{
		{Name: "A", URL: "http://a", TvgID: "a.id"},
		{Name: "B2", URL: "http://b-new", TvgID: "b.id"},
		{Name: "C", URL: "http://c-new"},
	})

	want := []string{"http://a", "http://b-new", "http://c-new", ""}
	for i, c := range chans {
		var got models.Channel
		db.Preload("Stream").First(&got, c.ID)
		gotURL := ""
		if got.Stream != nil {
			gotURL = got.Stream.URL
		}
		if gotURL != want[i] {
			t.Errorf("channel %s: stream url %q, want %q", c.Name, gotURL, want[i])
		}
	}
}
