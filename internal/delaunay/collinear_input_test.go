package delaunay

import (
	"strings"
	"testing"

	"Tessera/internal/geom"
)

// TestTriangulateReportsCollinearPoints checks that a point set with no triangulation is
// reported as such rather than answered with an empty mesh, because a caller cannot tell
// an empty answer apart from a set that happens to have no triangles.
func TestTriangulateReportsCollinearPoints(t *testing.T) {
	points := []geom.Point{
		{X: 0, Y: 1}, {X: 1, Y: 3}, {X: 2, Y: 5}, {X: 3, Y: 7}, {X: 4, Y: 9},
	}
	mesh, err := Triangulate(points)
	if err == nil {
		t.Fatalf("Triangulate accepted %d collinear points and returned a mesh with %d triangle(s)",
			len(points), len(mesh.Triangles))
	}
	if mesh != nil {
		t.Fatalf("a failed triangulation must not also return a mesh, got %d triangle(s)",
			len(mesh.Triangles))
	}
	if !strings.Contains(err.Error(), "one line") {
		t.Fatalf("the error is %q, which does not say that the points lie on one line", err)
	}
}
