package users

import (
	"errors"
	"testing"
)

func TestUpdateProfile(t *testing.T) {
	store := &fakeStore{}
	name := " Ana Baru "
	if _, err := NewService(store, fakeHasher{}).UpdateProfile(t.Context(), "id-1", ProfileChange{DisplayName: &name}); err != nil {
		t.Fatal(err)
	}
	if *store.change.DisplayName != "Ana Baru" || store.change.Timezone != nil {
		t.Errorf("change = %+v, want a trimmed name and no timezone", store.change)
	}
}

func TestUpdateProfileRefusesInvalidValues(t *testing.T) {
	store := &fakeStore{}
	name, zone := "  ", "Asia/Nowhere"
	_, err := NewService(store, fakeHasher{}).UpdateProfile(t.Context(), "id-1", ProfileChange{&name, &zone})
	var invalid *ValidationError
	if !errors.As(err, &invalid) || len(invalid.Fields) != 2 || invalid.Fields[0].Field != "displayName" || invalid.Fields[1].Field != "timezone" {
		t.Errorf("error = %+v", err)
	}
	if store.calls != 0 {
		t.Error("invalid data reached the store")
	}
}

func TestUnknownUser(t *testing.T) {
	service := NewService(&fakeStore{err: ErrNotFound}, fakeHasher{})
	if _, err := service.Get(t.Context(), "id-1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get: error = %v", err)
	}
	if _, err := service.UpdateProfile(t.Context(), "id-1", ProfileChange{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateProfile: error = %v", err)
	}
}
