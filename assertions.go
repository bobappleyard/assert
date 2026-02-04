package assert

import (
	"reflect"
	"regexp"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func Equal[T any](t testing.TB, got, expected T) bool {
	t.Helper()
	diff := cmp.Diff(expected, got, cmp.Exporter(allTypes), cmpopts.EquateErrors())
	if diff != "" {
		t.Error(diff)
		return false
	}
	return true
}

func Matches(t testing.TB, got, pattern string) bool {
	t.Helper()
	ok, _ := regexp.MatchString(pattern, got)
	if !ok {
		t.Errorf("got %s, doesn't match %s", got, pattern)
		return false
	}
	return true
}

func Nil(t testing.TB, got any) bool {
	t.Helper()
	if got != nil {
		t.Errorf("got %s, expecting nil", got)
		return false
	}
	return true
}

func True(t testing.TB, got bool) bool {
	t.Helper()
	if !got {
		t.Error("got false, expecting true")
		return false
	}
	return true
}

func False(t testing.TB, got bool) bool {
	t.Helper()
	if got {
		t.Error("got true, expecting false")
		return false
	}
	return true
}

func allTypes(t reflect.Type) bool {
	return true
}
