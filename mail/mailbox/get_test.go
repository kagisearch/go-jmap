package mailbox

import (
	"encoding/json"
	"testing"

	"git.sr.ht/~rockorager/go-jmap"
	"git.sr.ht/~rockorager/go-jmap/mail"
	"github.com/stretchr/testify/assert"
)

func TestGet(t *testing.T) {
	m := &Get{
		Account: "account-id",
	}
	req := &jmap.Request{}

	id := req.Invoke(m)
	assert.Equal(t, jmap.CallID("0"), id)

	data, err := json.Marshal(req)
	assert.NoError(t, err)
	expected := `{"using":["urn:ietf:params:jmap:mail"],"methodCalls":[["Mailbox/get",{"accountId":"account-id"},"0"]]}`
	assert.Equal(t, expected, string(data))

	t.Run("manual", func(t *testing.T) {
		m := &Get{
			Account: "account-id",
		}
		req = &jmap.Request{
			Using: []jmap.URI{mail.URI},
			Calls: []*jmap.Invocation{
				{
					Name:   "Mailbox/get",
					Args:   m,
					CallID: "manual",
				},
			},
		}
		data, err := json.Marshal(req)
		assert.NoError(t, err)
		expected := `{"using":["urn:ietf:params:jmap:mail"],"methodCalls":[["Mailbox/get",{"accountId":"account-id"},"manual"]]}`
		assert.Equal(t, expected, string(data))
	})
}

func TestMailboxMetadata(t *testing.T) {
	var m Mailbox
	err := json.Unmarshal([]byte(`{"id":"a","privateMetadata":{"example.com":{"color":"#ff8800"}},"metadata":{}}`), &m)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"color":"#ff8800"}`, string(m.PrivateMetadata["example.com"]))
	assert.Empty(t, m.Metadata)

	// Unset metadata stays off the wire, so a create or update never replaces
	// another client's namespaces.
	data, err := json.Marshal(&Mailbox{Name: "Inbox"})
	assert.NoError(t, err)
	assert.Equal(t, `{"name":"Inbox"}`, string(data))
}
