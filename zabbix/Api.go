package zabbix

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/yakumo-saki/zabbix-getter/ylog"
)

func (c *Client) PostApi(jsonStr string) (*http.Response, error) {
	var logger = ylog.GetLogger()

	// replace auth on payload when zbx >= 7.0
	payload := jsonStr
	if c.IsAfter70() {
		payload = RemoveAuth(payload)
	}

	req, _ := http.NewRequest("POST", c.Url, bytes.NewBuffer([]byte(payload)))
	req.Header.Set("Content-Type", "application/json")

	if c.IsAfter70() && c.Token != NOT_INIT {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	{
		p := jsonStr
		p = strings.ReplaceAll(p, c.Password, "<PASSWORD>")
		logger.T("Request", p) // htmlをstringで取得
	}

	client := new(http.Client)
	resp, err := client.Do(req)
	return resp, err
}

func RemoveAuth(jsonStr string) string {
	var logger = ylog.GetLogger()
	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
		logger.E("Could not parse API request while removing auth: ", err)
		return jsonStr
	}
	delete(payload, "auth")
	encoded, err := json.Marshal(payload)
	if err != nil {
		logger.E("Could not encode API request while removing auth: ", err)
		return jsonStr
	}
	return string(encoded)
}

func marshalAPIRequest(method string, params interface{}, auth interface{}, id int) (string, error) {
	request := struct {
		JSONRPC string      `json:"jsonrpc"`
		Method  string      `json:"method"`
		Params  interface{} `json:"params"`
		Auth    interface{} `json:"auth,omitempty"`
		ID      int         `json:"id"`
	}{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		Auth:    auth,
		ID:      id,
	}

	encoded, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}
