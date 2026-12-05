package state

import "testing"

func TestActorRef_Ref(t *testing.T) {
	cases := []struct {
		name string
		in   ActorRef
		want string
	}{
		{"player", ActorRef{UserId: 7}, "@7"},
		{"mob", ActorRef{MobInstanceId: 42}, "#42"},
		{"nobody", ActorRef{}, ""},
	}
	for _, c := range cases {
		if got := c.in.Ref(); got != c.want {
			t.Errorf("%s: Ref() = %q, want %q", c.name, got, c.want)
		}
	}
}
