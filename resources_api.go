package inboxroad

import (
	"encoding/json"
	"fmt"
	"net/url"
)

const contactListsPath = "/api/v2/contacts-lists/"
const emailTemplatesPath = "/api/v2/email-templates/"

// ResourcesAPI provides access to sending feedback, contact data and templates.
// Responses use the same status and body interface as the sending client.
type ResourcesAPI struct {
	client HTTPClientInterface
}

func (ir Inboxroad) Resources() *ResourcesAPI {
	return &ResourcesAPI{client: ir.httpClient}
}

func (r *ResourcesAPI) Bounces(query url.Values) (HTTPResponseInterface, error) {
	return r.get("/bounces", query)
}

func (r *ResourcesAPI) Complaints(query url.Values) (HTTPResponseInterface, error) {
	return r.get("/fbl", query)
}

func (r *ResourcesAPI) ContactLists(query url.Values) (HTTPResponseInterface, error) {
	return r.get(contactListsPath, query)
}

func (r *ResourcesAPI) ContactList(listID string) (HTTPResponseInterface, error) {
	return r.get(contactListPath(listID), nil)
}

func (r *ResourcesAPI) CreateContactList(payload StringAnyMap) (HTTPResponseInterface, error) {
	return r.post(contactListsPath, payload)
}

func (r *ResourcesAPI) Contacts(listID string, query url.Values) (HTTPResponseInterface, error) {
	return r.get(contactListPath(listID)+"contacts/", query)
}

func (r *ResourcesAPI) CreateContact(listID string, payload StringAnyMap) (HTTPResponseInterface, error) {
	return r.post(contactListPath(listID)+"contacts/", payload)
}

func (r *ResourcesAPI) EmailTemplates(query url.Values) (HTTPResponseInterface, error) {
	return r.get(emailTemplatesPath, query)
}

func (r *ResourcesAPI) EmailTemplateUsage(templateID string) (HTTPResponseInterface, error) {
	return r.get(emailTemplatesPath+url.PathEscape(templateID)+"/usage/", nil)
}

func contactListPath(listID string) string {
	return contactListsPath + url.PathEscape(listID) + "/"
}

func (r *ResourcesAPI) get(path string, query url.Values) (HTTPResponseInterface, error) {
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return r.client.NewRequest().Get(path)
}

func (r *ResourcesAPI) post(path string, payload StringAnyMap) (HTTPResponseInterface, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode Inboxroad API payload: %w", err)
	}
	return r.client.NewRequest().SetBody(string(body)).Post(path)
}
