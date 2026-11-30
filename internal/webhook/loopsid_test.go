package webhook

import (
	"net/http"
	"testing"

	notificationv1 "go.miloapis.com/milo/pkg/apis/notification/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Loops names a User's Contact by the Milo user ID once it has moved, and by its UID before; while it moves, Loops
// can send either. Each finds the Contact.
func TestReceiver_FindsAUsersContactByEitherLoopsUserID(t *testing.T) {
	for _, userID := range []string{"alice-uid", "user-123"} {
		t.Run(userID, func(t *testing.T) {
			contact := alice()
			contact.Spec.SubjectRef = &notificationv1.SubjectReference{APIGroup: "iam.miloapis.com", Kind: "User", Name: "user-123"}
			contact.Status.Providers = []notificationv1.ContactProviderStatus{{Name: "Loops", ID: "alice-uid"}}
			wh, c := newReceiver(t, nil, contact)

			e := loopsEvent{name: "contact.deleted", at: actAt, userID: userID}
			if code := deliverOnce(wh, e, "msg-"+userID); code != http.StatusOK {
				t.Fatalf("answered %d, want 200", code)
			}
			cond := contactCondition(t, c, "LoopsContactReady")
			if cond == nil || cond.Status != metav1.ConditionFalse {
				t.Fatalf("the event for userId %s did not reach the Contact: LoopsContactReady = %+v", userID, cond)
			}
		})
	}
}
