package zabbix

import (
	"encoding/json"
	"io"

	"github.com/yakumo-saki/zabbix-getter/ylog"
)

// request
// {
//   "jsonrpc": "2.0",
//   "method": "history.get",
//   "params": {
// 	    "output": "extend",
// 	    "history": 0,
// 	    "itemids": "23296",
// 	    "sortfield": "clock",
// 	    "sortorder": "DESC",
// 	    "limit": 10
//   },
// "auth": "038e1d7b1735c6a5436ee9eae095879e",
// "id": 1
// }

// response
// {
// 	"itemid": "23296",
// 	"clock": "1351090996",
// 	"value": "0.085",
// 	"ns": "563157632"
// },

type GetHistoryApiResult struct {
	Jsonrpc string
	Result  []HistoryResult `json:",omitempty"`
	Error   zabbixError
	Id      int
}

type HistoryResult struct {
	Itemid string `json:"itemid"`
	Clock  string `json:"clock"`
	Value  string `json:"value"`
	Ns     string `json:"ns"`
}

// Authenticate to zabbix and get authenticate token
func (c *Client) GetHistory(url string, token string, itemId string) (HistoryResult, error) {
	var logger = ylog.GetLogger()

	jsonStr, err := marshalAPIRequest("history.get", map[string]interface{}{
		"output":   "extend",
		"history":  0,
		"itemids":  itemId,
		"sortfield": "clock",
		"sortorder": "DESC",
		"limit":    1,
	}, token, 3)
	if err != nil {
		return HistoryResult{}, &ZabbixError{Msg: "Error while creating API request. (history.get)", Err: err}
	}

	logger.T("Request\n", redactJSONSecrets([]byte(jsonStr), false))

	resp, err := c.PostApi(jsonStr)
	if err != nil {
		return HistoryResult{}, &ZabbixError{
			Msg: "Error while API request. (history.get)",
			Err: err,
		}
	}

	byteArray, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	logger.T("Response\n", redactJSONSecrets(byteArray, false))

	// parse JSON
	var decode_data GetHistoryApiResult
	if err := json.Unmarshal(byteArray, &decode_data); err != nil {
		logger.D(err)
		logger.D(redactJSONSecrets(byteArray, false))
		return HistoryResult{}, &ZabbixError{Msg: "Error while parsing json.\n" + redactJSONSecrets(byteArray, false), Err: err}
	}
	if decode_data.Error.Code != 0 {
		return HistoryResult{}, &ZabbixError{Msg: decode_data.Error.Error()}
	}

	// 表示
	if len(decode_data.Result) < 1 {
		return HistoryResult{}, &ZabbixError{
			Msg: "No historys found",
		}
	}

	return decode_data.Result[0], nil
}

// Get Latest value from history.
// returns latest value, clock(unixtime), error
func (c *Client) GetLatestHistoryValue(itemId string) (string, string, error) {
	history, err := c.GetHistory(c.Url, c.Token, itemId)
	if err != nil {
		return "", "", err
	}
	return history.Value, history.Clock, nil
}
