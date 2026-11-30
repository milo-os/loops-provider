package util

import (
	"slices"
	"testing"

	notificationv1 "go.miloapis.com/milo/pkg/apis/notification/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func TestLoopsUserIDs(t *testing.T) {
	user := &notificationv1.SubjectReference{APIGroup: "iam.miloapis.com", Kind: "User", Name: "user-123"}
	recorded := func(id string) notificationv1.ContactStatus {
		return notificationv1.ContactStatus{Providers: []notificationv1.ContactProviderStatus{{Name: "Loops", ID: id}}}
	}
	for name, tc := range map[string]struct {
		subject *notificationv1.SubjectReference
		status  notificationv1.ContactStatus
		want    []string
	}{
		"newsletter contact, never written": {nil, notificationv1.ContactStatus{}, []string{"contact-uid"}},
		"user's contact, never written":     {user, notificationv1.ContactStatus{}, []string{"user-123"}},
		"user's contact, moved":             {user, recorded("user-123"), []string{"user-123"}},
		"user's contact, still under UID":   {user, recorded("contact-uid"), []string{"contact-uid", "user-123"}},
	} {
		t.Run(name, func(t *testing.T) {
			c := &notificationv1.Contact{
				ObjectMeta: metav1.ObjectMeta{UID: types.UID("contact-uid")},
				Spec:       notificationv1.ContactSpec{SubjectRef: tc.subject},
				Status:     tc.status,
			}
			if got := LoopsUserIDs(c); !slices.Equal(got, tc.want) {
				t.Errorf("LoopsUserIDs() = %v, want %v", got, tc.want)
			}
		})
	}
}
