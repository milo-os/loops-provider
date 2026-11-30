package util

import (
	notificationmiloapiscomv1alpha1 "go.miloapis.com/milo/pkg/apis/notification/v1alpha1"
)

// LoopsProviderName names Loops in a Contact's status.providers.
const LoopsProviderName = "Loops"

// LoopsUserID is the userId a Contact should have in Loops. A User's Contact uses the Milo user ID, which is the
// userId rudderstack-provider sends for that person, so Loops matches those events to the contact. Any other Contact,
// such as a newsletter sign-up, uses its UID.
func LoopsUserID(c *notificationmiloapiscomv1alpha1.Contact) string {
	if s := c.Spec.SubjectRef; s != nil && s.Kind == "User" && s.Name != "" {
		return s.Name
	}
	return string(c.UID)
}

// RecordedLoopsUserID is the userId the Contact was last written to Loops under, from its status, or "" when it has
// not been written.
func RecordedLoopsUserID(c *notificationmiloapiscomv1alpha1.Contact) string {
	for _, p := range c.Status.Providers {
		if p.Name == LoopsProviderName {
			return p.ID
		}
	}
	return ""
}

// CurrentLoopsUserID is the userId Loops holds the Contact under: the recorded one, or the one it will be created
// under when it has not been written yet.
func CurrentLoopsUserID(c *notificationmiloapiscomv1alpha1.Contact) string {
	if id := RecordedLoopsUserID(c); id != "" {
		return id
	}
	return LoopsUserID(c)
}

// LoopsUserIDs are the userIds Loops may hold the Contact under: the current one and, while the contact moves to a
// new one, that one too.
func LoopsUserIDs(c *notificationmiloapiscomv1alpha1.Contact) []string {
	current, want := CurrentLoopsUserID(c), LoopsUserID(c)
	if current == want {
		return []string{current}
	}
	return []string{current, want}
}
