package v1alpha1

import "testing"

func TestLateInitializeLeavesObservedEvalUnset(t *testing.T) {
	r := &UploadPreset{}
	changed, err := r.LateInitialize([]byte(`{"eval":"observed eval","moderation":"manual"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !changed || r.Spec.ForProvider.Moderation == nil || *r.Spec.ForProvider.Moderation != "manual" {
		t.Fatal("expected other observed fields to be late-initialized")
	}
	if r.Spec.ForProvider.Eval != nil {
		t.Fatalf("observed eval must remain unset, got %q", *r.Spec.ForProvider.Eval)
	}
}

func TestLateInitializePreservesConfiguredEval(t *testing.T) {
	configured := "configured eval"
	r := &UploadPreset{}
	r.Spec.ForProvider.Eval = &configured
	if _, err := r.LateInitialize([]byte(`{"eval":"observed eval"}`)); err != nil {
		t.Fatal(err)
	}
	if r.Spec.ForProvider.Eval == nil || *r.Spec.ForProvider.Eval != configured {
		t.Fatal("configured eval must remain unchanged")
	}
}
