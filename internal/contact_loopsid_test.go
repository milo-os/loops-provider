package controller

import (
	"testing"

	"go.miloapis.com/email-provider-loops/internal/util"
	notificationv1 "go.miloapis.com/milo/pkg/apis/notification/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// readyAtGeneration1 is the Loops condition of a Contact last written at generation 1, with reason.
func readyAtGeneration1(reason string) metav1.Condition {
	status := metav1.ConditionTrue
	if reason == LoopsContactMissingInLoopsReason {
		status = metav1.ConditionFalse
	}
	return metav1.Condition{Type: LoopsContactReadyCondition, Status: status, Reason: reason,
		ObservedGeneration: 1, LastTransitionTime: metav1.Now()}
}

// usersContact is a User's Contact, held in Loops under recorded ("" when never written).
func usersContact(generation int64, recorded string, conditions ...metav1.Condition) *notificationv1.Contact {
	c := contactAtGeneration(generation, conditions...)
	c.Spec.SubjectRef = &notificationv1.SubjectReference{APIGroup: "iam.miloapis.com", Kind: "User", Name: "user-123"}
	if recorded != "" {
		c.Status.Providers = []notificationv1.ContactProviderStatus{{Name: "Loops", ID: recorded}}
	}
	return c
}

func userIDs(bodies []map[string]any) []any {
	ids := make([]any, 0, len(bodies))
	for _, b := range bodies {
		ids = append(ids, b["userId"])
	}
	return ids
}

// A User's Contact is created in Loops under the Milo user ID, the userId rudderstack-provider sends for that person.
func TestReconcile_UsersContactIsCreatedUnderTheUserID(t *testing.T) {
	bodies, got := reconcileContactAgainstLoops(t, usersContact(1, ""))
	if len(bodies) != 1 || bodies[0]["userId"] != "user-123" {
		t.Fatalf("upserts went to userIds %v, want [user-123]", userIDs(bodies))
	}
	if id := util.RecordedLoopsUserID(got); id != "user-123" {
		t.Errorf("recorded Loops userId %q, want user-123", id)
	}
}

// A Contact without a user, such as a newsletter sign-up, keeps its UID.
func TestReconcile_ContactWithoutAUserIsCreatedUnderItsUID(t *testing.T) {
	bodies, got := reconcileContactAgainstLoops(t, contactAtGeneration(1))
	if len(bodies) != 1 || bodies[0]["userId"] != "contact-uid" {
		t.Fatalf("upserts went to userIds %v, want [contact-uid]", userIDs(bodies))
	}
	if id := util.RecordedLoopsUserID(got); id != "contact-uid" {
		t.Errorf("recorded Loops userId %q, want contact-uid", id)
	}
}

// A contact held under its UID moves to the user ID without a spec change: a Contact written before this change, or
// a newsletter Contact its person signed up with. The first write names it by the userId Loops holds, so an email
// changed since carries over; the second matches it by email and gives it the user ID.
func TestReconcile_ContactHeldUnderItsUIDMovesToTheUserID(t *testing.T) {
	for name, contact := range map[string]*notificationv1.Contact{
		"no spec change": usersContact(1, "contact-uid", readyAtGeneration1(LoopsContactCreatedReason)),
		"spec change":    usersContact(2, "contact-uid", readyAtGeneration1(LoopsContactUpdatedReason)),
	} {
		t.Run(name, func(t *testing.T) {
			bodies, got := reconcileContactAgainstLoops(t, contact)
			if len(bodies) != 2 || bodies[0]["userId"] != "contact-uid" || bodies[1]["userId"] != "user-123" {
				t.Fatalf("upserts went to userIds %v, want [contact-uid user-123]", userIDs(bodies))
			}
			for _, b := range bodies {
				if b["email"] != "alice@example.com" {
					t.Errorf("upsert lost the email, which Loops matches the move by: %v", b)
				}
			}
			if id := util.RecordedLoopsUserID(got); id != "user-123" {
				t.Errorf("recorded Loops userId %q, want user-123", id)
			}
		})
	}
}

// A contact Loops reported deleted gets no Loops write, which would re-create a contact a person may have removed:
// not when it would move, and not when its spec changes, as when a newsletter Contact gains its user after the
// deletion.
func TestReconcile_ContactDeletedInLoopsIsNotWritten(t *testing.T) {
	newsletterGainsItsUser := usersContact(2, "contact-uid", readyAtGeneration1(LoopsContactMissingInLoopsReason))
	for name, contact := range map[string]*notificationv1.Contact{
		"user's contact under its UID":                  usersContact(1, "contact-uid", readyAtGeneration1(LoopsContactMissingInLoopsReason)),
		"newsletter contact gains its user":             newsletterGainsItsUser,
		"newsletter contact gains its user (no record)": usersContact(2, "", readyAtGeneration1(LoopsContactMissingInLoopsReason)),
	} {
		t.Run(name, func(t *testing.T) {
			bodies, got := reconcileContactAgainstLoops(t, contact)
			if len(bodies) != 0 {
				t.Fatalf("upserts went to userIds %v, want none", userIDs(bodies))
			}
			if id, want := util.RecordedLoopsUserID(got), util.RecordedLoopsUserID(contact); id != want {
				t.Errorf("recorded Loops userId %q, want it unchanged (%q)", id, want)
			}
		})
	}
}

// A contact already under the user ID is left alone.
func TestReconcile_ContactUnderTheUserIDIsLeftAlone(t *testing.T) {
	bodies, _ := reconcileContactAgainstLoops(t, usersContact(1, "user-123", readyAtGeneration1(LoopsContactUpdatedReason)))
	if len(bodies) != 0 {
		t.Fatalf("upserts went to userIds %v, want none", userIDs(bodies))
	}
}
