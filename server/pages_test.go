package main

import (
	"context"
	"errors"
	"testing"
)

var bg = context.Background()

func mk(t *testing.T, s *Store, parent int64, kind, title string) Page {
	t.Helper()
	p, err := s.createPage(bg, parent, kind, title)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func ids(ps []Page) []int64 {
	out := make([]int64, len(ps))
	for i, p := range ps {
		out[i] = p.ID
	}
	return out
}

func TestNewPageIsHidden(t *testing.T) {
	s := newTestStore(t)
	p := mk(t, s, 1, "piece", "Ring")
	if p.Visible || p.Slug != "ring" || p.Position != 0 {
		t.Fatalf("%+v", p)
	}
	pub, err := s.isPublic(bg, p.ID)
	if err != nil || pub {
		t.Fatalf("public=%v err=%v", pub, err)
	}
}

func TestCreateRejectsEmptyTitle(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.createPage(bg, 1, "piece", "   "); err == nil {
		t.Fatal("want error")
	}
}

func TestMoveBelowDescendantFails(t *testing.T) {
	s := newTestStore(t)
	a := mk(t, s, 1, "category", "A")
	b := mk(t, s, a.ID, "category", "B")
	c := mk(t, s, b.ID, "category", "C")
	if err := s.movePage(bg, a.ID, c.ID, 0); !errors.Is(err, ErrCycle) {
		t.Fatalf("got %v", err)
	}
	if err := s.movePage(bg, a.ID, a.ID, 0); !errors.Is(err, ErrCycle) {
		t.Fatalf("self move: %v", err)
	}
}

func TestMoveRootFails(t *testing.T) {
	s := newTestStore(t)
	a := mk(t, s, 1, "category", "A")
	if err := s.movePage(bg, 1, a.ID, 0); !errors.Is(err, ErrRoot) {
		t.Fatalf("got %v", err)
	}
}

func TestMoveKeepsSubtree(t *testing.T) {
	s := newTestStore(t)
	a := mk(t, s, 1, "category", "A")
	b := mk(t, s, 1, "category", "B")
	c := mk(t, s, a.ID, "piece", "C")
	if err := s.movePage(bg, a.ID, b.ID, 0); err != nil {
		t.Fatal(err)
	}
	kids, _ := s.children(bg, a.ID, true)
	if len(kids) != 1 || kids[0].ID != c.ID {
		t.Fatalf("a's children: %v", ids(kids))
	}
	under, _ := s.children(bg, b.ID, true)
	if len(under) != 1 || under[0].ID != a.ID {
		t.Fatalf("b's children: %v", ids(under))
	}
}

func TestPositionsStayDense(t *testing.T) {
	s := newTestStore(t)
	a := mk(t, s, 1, "category", "A")
	b := mk(t, s, 1, "category", "B")
	c := mk(t, s, 1, "category", "C")
	d := mk(t, s, a.ID, "piece", "D")
	if err := s.movePage(bg, b.ID, a.ID, 0); err != nil {
		t.Fatal(err)
	}
	root, _ := s.children(bg, 1, true)
	for i, p := range root {
		if p.Position != i {
			t.Fatalf("root positions: %+v", root)
		}
	}
	if got := ids(root); len(got) != 2 || got[0] != a.ID || got[1] != c.ID {
		t.Fatalf("root order: %v", got)
	}
	under, _ := s.children(bg, a.ID, true)
	if got := ids(under); len(got) != 2 || got[0] != b.ID || got[1] != d.ID {
		t.Fatalf("a order: %v", got)
	}
	// reorder inside the same parent
	if err := s.movePage(bg, c.ID, 1, 0); err != nil {
		t.Fatal(err)
	}
	root, _ = s.children(bg, 1, true)
	if got := ids(root); got[0] != c.ID || got[1] != a.ID {
		t.Fatalf("after reorder: %v", got)
	}
}

func TestHiddenParentHidesChild(t *testing.T) {
	s := newTestStore(t)
	a := mk(t, s, 1, "category", "A")
	b := mk(t, s, a.ID, "piece", "B")
	s.setVisible(bg, b.ID, true)
	if pub, _ := s.isPublic(bg, b.ID); pub {
		t.Fatal("child of a hidden page must not be public")
	}
	s.setVisible(bg, a.ID, true)
	if pub, _ := s.isPublic(bg, b.ID); !pub {
		t.Fatal("child must be public when all ancestors are visible")
	}
}

func TestAncestorsAndSubtree(t *testing.T) {
	s := newTestStore(t)
	a := mk(t, s, 1, "category", "A")
	b := mk(t, s, a.ID, "category", "B")
	c := mk(t, s, b.ID, "piece", "C")
	anc, _ := s.ancestors(bg, c.ID)
	if got := ids(anc); len(got) != 3 || got[0] != 1 || got[1] != a.ID || got[2] != b.ID {
		t.Fatalf("ancestors: %v", got)
	}
	sub, _ := s.subtree(bg, a.ID)
	if len(sub) != 3 {
		t.Fatalf("subtree: %v", ids(sub))
	}
}

func TestSetTitleUpdatesSlug(t *testing.T) {
	s := newTestStore(t)
	a := mk(t, s, 1, "piece", "Alt")
	if err := s.setTitle(bg, a.ID, "Neu & Schön"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.page(bg, a.ID)
	if got.Title != "Neu & Schön" || got.Slug != "neu-schoen" {
		t.Fatalf("%+v", got)
	}
}

func TestPageNotFound(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.page(bg, 12345); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestTreeIncludesHidden(t *testing.T) {
	s := newTestStore(t)
	a := mk(t, s, 1, "category", "A")
	mk(t, s, a.ID, "piece", "B")
	tree, err := s.tree(bg)
	if err != nil {
		t.Fatal(err)
	}
	if tree.Page.ID != 1 || len(tree.Children) != 1 || len(tree.Children[0].Children) != 1 {
		t.Fatalf("%+v", tree)
	}
}
