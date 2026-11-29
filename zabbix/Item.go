package zabbix

import (
	"encoding/json"
	"io"

	"github.com/yakumo-saki/zabbix-getter/ylog"
)

// request
// {
//     "jsonrpc": "2.0",
//     "method": "item.get",
//     "params": {
//         "output": "extend",
//         "hostids": "10084",
//         "search": {
//             "key_": "system"
//         },
//         "sortfield": "name"
//     },
//     "auth": "038e1d7b1735c6a5436ee9eae095879e",
//     "id": 1
// }

// response
// {
//     "jsonrpc": "2.0",
//     "result": [
//         {
//             "itemid": "23298",
//             "type": "0",
//             "snmp_community": "",
//             "snmp_oid": "",
//             "hostid": "10084",
//             "name": "Context switches per second",
//             "key_": "system.cpu.switches",
//             "delay": "60",
//             "history": "7",
//             "trends": "365",
//             "lastvalue": "2552",
//             "lastclock": "1351090998",
//             "prevvalue": "2641",
//             "state": "0",
//             "status": "0",
//             "value_type": "3",
//             "trapper_hosts": "",
//             "units": "sps",
//             "multiplier": "0",
//             "delta": "1",
//             "snmpv3_securityname": "",
//             "snmpv3_securitylevel": "0",
//             "snmpv3_authpassphrase": "",
//             "snmpv3_privpassphrase": "",
//             "formula": "1",
//             "error": "",
//             "lastlogsize": "0",
//             "logtimefmt": "",
//             "templateid": "22680",
//             "valuemapid": "0",
//             "delay_flex": "",
//             "params": "",
//             "ipmi_sensor": "",
//             "data_type": "0",
//             "authtype": "0",
//             "username": "",
//             "password": "",
//             "publickey": "",
//             "privatekey": "",
//             "mtime": "0",
//             "lastns": "564054253",
//             "flags": "0",
//             "filter": "",
//             "interfaceid": "1",
//             "port": "",
//             "description": "",
//             "inventory_link": "0",
//             "lifetime": "0"
//         },...
// 	]
// }

type GetItemApiResult struct {
	Jsonrpc string
	Result  []ItemResult `json:",omitempty"`
	Error   zabbixError
	Id      int
}

type ItemResult struct {
	Itemid    string `json:"itemId"`
	Hostid    string `json:"hostId"`
	Key_      string `json:"key_"`
	Name      string `json:"name"`
	Lastvalue string `json:"lastvalue"`
	Lastclock string `json:"lastclock"`
	Units     string `json:"units"`
}

// Authenticate to zabbix and get authenticate token
func (c *Client) GetItem(hostId string, itemname string) (ItemResult, error) {
	var logger = ylog.GetLogger()

	jsonStr, err := marshalAPIRequest("item.get", map[string]interface{}{
		"output": []string{"itemid", "hostid", "key_", "name", "lastvalue", "lastclock", "units"},
		"search": map[string]string{"key_": itemname},
		"hostids": []string{hostId},
	}, c.Token, 3)
	if err != nil {
		return ItemResult{}, &ZabbixError{Msg: "Error while creating API request. (item.get)", Err: err}
	}

	logger.T("Request\n", redactJSONSecrets([]byte(jsonStr), false))

	resp, err := c.PostApi(jsonStr)
	if err != nil {
		return ItemResult{}, &ZabbixError{Msg: "Error while API request. (item.get)", Err: err}
	}

	// expected result
	// {"jsonrpc":"2.0","result":"057466f9a6cb65b3d57d9460cc792b9b","id":1}
	byteArray, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	logger.T("Response\n", redactJSONSecrets(byteArray, false))

	// parse JSON
	var decode_data GetItemApiResult
	if err := json.Unmarshal(byteArray, &decode_data); err != nil {
		logger.D(err)
		logger.E(redactJSONSecrets(byteArray, false))
		return ItemResult{}, &ZabbixError{Msg: "Error while parsing json.\n" + redactJSONSecrets(byteArray, false), Err: err}
	}
	if decode_data.Error.Code != 0 {
		return ItemResult{}, &ZabbixError{Msg: decode_data.Error.Error()}
	}

	// 表示
	logger.T(decode_data.Result)

	// check return item key is actualy match. (api is like search)
	var ret ItemResult
	retOK := false
	for _, v := range decode_data.Result {
		// fmt.Println(v, v.Key_, itemname)
		if v.Key_ == itemname {
			ret = v
			retOK = true
			break
		}
	}

	if !retOK {
		return ItemResult{}, &ZabbixError{Msg: "No matching item in result."}
	}

	return ret, nil
}
