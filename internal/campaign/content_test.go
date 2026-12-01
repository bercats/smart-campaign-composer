//go:build integration

package campaign_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/campaign"
	"github.com/bercats/smart-campaign-composer/internal/content"
	"github.com/bercats/smart-campaign-composer/internal/db"
)

// The database decides every race about the copy. These are the conditional UPDATEs on their
// own: the handler looks at the campaign first, and that look is not what makes it safe.
func TestTheDatabaseDecidesWhoWritesTheCopy(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	created, err := campaign.Create(ctx, pool, "b")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	copy := content.Content{SMS: "s", EmailSubject: "s", EmailBody: "b"}
	lengths := content.Measure(copy, "")
	ok := func(what string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	refused := func(what string, err error) {
		t.Helper()
		if !errors.Is(err, campaign.ErrConflict) {
			t.Errorf("%s: want ErrConflict, got %v", what, err)
		}
	}
	now := func() campaign.Campaign {
		t.Helper()
		c, err := campaign.Get(ctx, pool, id)
		ok("get", err)
		return c
	}

	_, err = campaign.StartGeneration(ctx, pool, id, 0, time.Minute)
	refused("a generation for a draft", err)
	ok("derive", campaign.DeriveAudience(ctx, pool, id, "b", ruleBrief))

	lease, err := campaign.StartGeneration(ctx, pool, id, 1, time.Minute)
	ok("the first generation", err)
	if !now().Generating {
		t.Errorf("the campaign is not generating under a live lease")
	}
	_, err = campaign.StartGeneration(ctx, pool, id, 1, time.Minute)
	refused("a second generation", err)
	refused("a manual save while a generation runs", campaign.SaveContent(ctx, pool, id, 0, copy, lengths))
	refused("deriving the audience while a generation runs", campaign.DeriveAudience(ctx, pool, id, "b", ruleBrief))

	// A lease that is not this generation's saves nothing and frees nothing.
	stale := lease.Add(-time.Hour)
	refused("a save on another lease", campaign.SaveGenerated(ctx, pool, id, stale, copy, lengths))
	ok("end another lease", campaign.EndGeneration(ctx, pool, id, stale))
	if c := now(); !c.Generating || c.Content != nil {
		t.Fatalf("another lease changed the campaign: %+v", c)
	}

	ok("the holder saves", campaign.SaveGenerated(ctx, pool, id, lease, copy, lengths))
	if c := now(); c.Status != "content_ready" || c.ContentVersion != 2 || c.Generating || c.Content == nil || *c.Content != copy || *c.Lengths != lengths {
		t.Fatalf("after the generation's save: %+v", c)
	}
	refused("a second save on a lease that was given back", campaign.SaveGenerated(ctx, pool, id, lease, copy, lengths))

	refused("a manual save from an old version", campaign.SaveContent(ctx, pool, id, 1, copy, lengths))
	ok("a manual save from the current version", campaign.SaveContent(ctx, pool, id, 2, copy, lengths))
	if c := now(); c.ContentVersion != 3 {
		t.Errorf("the version is %d after two saves", c.ContentVersion)
	}

	// A generation starts only from the version its tab shows. One that still shows the copy
	// from before the edit takes no lease, so it cannot replace an edit it never showed.
	_, err = campaign.StartGeneration(ctx, pool, id, 2, time.Minute)
	refused("a generation from the version before the edit", err)
	if now().Generating {
		t.Errorf("a generation from an old version took the lease")
	}

	// A lease runs out on the database clock. The next generation takes it, and the one that
	// held it before can no longer save or free it.
	first, err := campaign.StartGeneration(ctx, pool, id, 3, time.Millisecond)
	ok("a short lease", err)
	time.Sleep(50 * time.Millisecond)
	if now().Generating {
		t.Errorf("a lease that ran out still counts")
	}
	second, err := campaign.StartGeneration(ctx, pool, id, 3, time.Minute)
	ok("a generation after the lease ran out", err)
	refused("a save by the generation whose lease ran out", campaign.SaveGenerated(ctx, pool, id, first, copy, lengths))
	ok("end the lease that ran out", campaign.EndGeneration(ctx, pool, id, first))
	if !now().Generating {
		t.Errorf("the generation whose lease ran out freed the next one's lease")
	}
	ok("end", campaign.EndGeneration(ctx, pool, id, second))

	// A lease that ran out no longer keeps an edit out. The edit is saved, and the generation
	// that held the lease finds it gone: it saves nothing over the edit.
	late, err := campaign.StartGeneration(ctx, pool, id, 3, time.Millisecond)
	ok("another short lease", err)
	time.Sleep(50 * time.Millisecond)
	edit := content.Content{SMS: "edit", EmailSubject: "s", EmailBody: "b"}
	ok("an edit after the lease ran out", campaign.SaveContent(ctx, pool, id, 3, edit, lengths))
	refused("a save by the late generation over the edit", campaign.SaveGenerated(ctx, pool, id, late, copy, lengths))
	if c := now(); *c.Content != edit || c.ContentVersion != 4 {
		t.Errorf("the late generation overwrote the edit: %+v", c)
	}

	// Deriving the audience again discards the copy with its lengths and moves the version on:
	// an edit that was checked against the audience before is stale now.
	ok("derive again", campaign.DeriveAudience(ctx, pool, id, "b", ruleBrief))
	if c := now(); c.Status != "audience_ready" || c.Content != nil || c.Lengths != nil || c.ContentVersion != 5 {
		t.Errorf("after deriving again: %+v", c)
	}
	refused("an edit from before the audience was derived again", campaign.SaveContent(ctx, pool, id, 4, copy, lengths))
	ok("an edit from after it", campaign.SaveContent(ctx, pool, id, 5, copy, lengths))
}

// The longest first name is counted in code points, like the limits, over everyone the rule
// matches, with or without consent.
func TestLongestFirstName(t *testing.T) {
	pool := db.Open(t)
	ctx := context.Background()
	longest := func(id int64) string {
		t.Helper()
		name, err := campaign.LongestFirstName(ctx, pool, id)
		if err != nil {
			t.Fatal(err)
		}
		return name
	}
	c, err := campaign.Create(ctx, pool, "b")
	if err != nil {
		t.Fatal(err)
	}
	if err := campaign.DeriveAudience(ctx, pool, c.ID, "b", ruleBrief); err != nil {
		t.Fatal(err)
	}
	// Gülizar Nurhayat has no email consent, and is still whom the copy has to fit.
	if got := longest(c.ID); got != "Gülizar Nurhayat" {
		t.Errorf("the longest name is %q", got)
	}
	// Ten letters of two bytes each are more bytes than her 16 letters, and fewer letters.
	if _, err := pool.Exec(ctx, `UPDATE users SET first_name = 'şşşşşşşşşş' WHERE first_name = 'Ayşe'`); err != nil {
		t.Fatal(err)
	}
	if got := longest(c.ID); got != "Gülizar Nurhayat" {
		t.Errorf("counted in bytes: the longest name is %q", got)
	}
	// Two names of one length: the same one on every call.
	if _, err := pool.Exec(ctx, `UPDATE users SET first_name = 'Abdurrahman Musa' WHERE first_name = 'Mehmet'`); err != nil {
		t.Fatal(err)
	}
	if got := longest(c.ID); got != "Abdurrahman Musa" {
		t.Errorf("of two names of 16 letters: %q", got)
	}
	if err := campaign.DeriveAudience(ctx, pool, c.ID, "b", ruleNobody); err != nil {
		t.Fatal(err)
	}
	if got := longest(c.ID); got != "" {
		t.Errorf("with nobody matched the longest name is %q", got)
	}
}
