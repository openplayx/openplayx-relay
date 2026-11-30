package main

import (
	"testing"
	"time"
)

func TestManagedSpaceLeaseExpiresWithoutCentralContact(t *testing.T) {
	a, p, _ := managedFixture(t)
	p.SchemaVersion = 2
	p.Policies[0].UserID = ""
	p.Policies[0].SpaceID = "space_a"
	p.Policies[0].Connectors = nil
	p.Policies[0].Services = nil
	p.Policies[0].Devices[0].Allowed = nil
	p.ValidUntil = time.Now().Add(100 * time.Millisecond)
	plan, identities, err := a.plan(p)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.runtime.Apply(p, plan, identities); err != nil {
		t.Fatal(err)
	}
	defer a.runtime.Stop()
	defer a.stopSpaceLease()
	a.renewSpaceLease(p)
	// A newer lease must outlive the old timer, including the same revision.
	p.ValidUntil = time.Now().Add(400 * time.Millisecond)
	a.renewSpaceLease(p)
	time.Sleep(150 * time.Millisecond)
	a.runtime.mu.Lock()
	active := len(a.runtime.snapshot.principals)
	a.runtime.mu.Unlock()
	if active != 1 {
		t.Fatal("renewed space lease expired early")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		a.runtime.mu.Lock()
		active = len(a.runtime.snapshot.principals)
		a.runtime.mu.Unlock()
		if active == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if active != 0 {
		t.Fatal("offline centre left space credentials authorized")
	}
	if _, _, err = a.plan(p); err == nil {
		t.Fatal("expired space lease accepted")
	}
	p.ValidUntil = time.Now().Add(time.Minute)
	p.Policies[0].UserID = "account_also_set"
	if _, _, err = a.plan(p); err == nil {
		t.Fatal("ambiguous space/account ownership accepted")
	}
}
