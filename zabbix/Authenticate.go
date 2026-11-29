package zabbix

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/yakumo-saki/zabbix-getter/ylog"
)

type authenticateResult struct {
	Jsonrpc string
	Result  string
	Error   zabbixError
	Id      int
}

type logoutResult struct {
	Jsonrpc string
	Result  bool
	Id      int
}

type zabbixError struct {
	Code    int
	Message string
	Data    string
}

func (e zabbixError) Error() string {
	if e.Data == "" {
		return fmt.Sprintf("Zabbix API error %d: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("Zabbix API error %d: %s: %s", e.Code, e.Message, e.Data)
}

func (c *Client) Authenticate() error {
	var logger = ylog.GetLogger()
	result, errcode, err := AuthenticateAfter54(c.Url, c.User, c.Password)
	if errcode == -32602 {
		// zabbix 5.4以前
		// -32602 "unexpected parameter user"
		result, _, err = AuthenticateBefore54(c.Url, c.User, c.Password)
	}

	if err != nil {
		return err
	}

	c.Token = result
	logger.D("Authentication succeeded")
	return nil
}

// Authenticate to zabbix and get authenticate token
func (c *Client) AuthenticateApi(url string, username string, password string) (string, int, error) {
	var logger = ylog.GetLogger()

	jsonStr, err := marshalAPIRequest("user.login", map[string]string{
		"username": username,
		"password": password,
	}, nil, 1)
	if err != nil {
		return "", -1, err
	}

	resp, err := c.PostApi(jsonStr)
	if err != nil {
		return "", -1, &ZabbixError{Msg: "Error while API request. (user.login)", Err: err}
	}

	// expected result
	// {"jsonrpc":"2.0","result":"057466f9a6cb65b3d57d9460cc792b9b","id":1}
	byteArray, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	logger.T("Response", redactJSONSecrets(byteArray, true))

	// parse JSON
	var decode_data authenticateResult
	if err := json.Unmarshal(byteArray, &decode_data); err != nil {
		return "", -1, err
	}

	// check authorize success
	if decode_data.Error.Code != 0 {
		return "", -1, fmt.Errorf("login failed: error %d %s", decode_data.Error.Code, decode_data.Error.Data)
	}

	// 表示
	// logger.D(decode_data.Result)
	return decode_data.Result, 0, nil
}

// Authenticate to zabbix and get authenticate token
func AuthenticateAfter54(url string, username string, password string) (string, int, error) {
	var logger = ylog.GetLogger()

	jsonStr, err := marshalAPIRequest("user.login", map[string]string{
		"username": username,
		"password": password,
	}, nil, 1)
	if err != nil {
		return "", -1, err
	}

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer([]byte(jsonStr)))
	req.Header.Set("Content-Type", "application/json")

	client := new(http.Client)
	resp, err := client.Do(req)
	if err != nil {
		return "", -1, &ZabbixError{Msg: "Error while API request. (user.login)", Err: err}
	}

	// expected result
	// {"jsonrpc":"2.0","result":"057466f9a6cb65b3d57d9460cc792b9b","id":1}
	byteArray, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	logger.T("Response", redactJSONSecrets(byteArray, true))

	// parse JSON
	var decode_data authenticateResult
	if err := json.Unmarshal(byteArray, &decode_data); err != nil {
		return "", -1, err
	}

	// check authorize success
	if decode_data.Error.Code != 0 {
		return "", decode_data.Error.Code, fmt.Errorf("login failed: error %d %s", decode_data.Error.Code, decode_data.Error.Data)
	}

	// 表示
	// logger.D(decode_data.Result)
	return decode_data.Result, 0, nil
}

// Authenticate to zabbix and get authenticate token
func AuthenticateBefore54(url string, username string, password string) (string, int, error) {
	var logger = ylog.GetLogger()

	jsonStr, err := marshalAPIRequest("user.login", map[string]string{
		"user":     username,
		"password": password,
	}, json.RawMessage("null"), 1)
	if err != nil {
		return "", -1, err
	}
	logger.T("Sending", redactJSONSecrets([]byte(jsonStr), false))

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer([]byte(jsonStr)))
	req.Header.Set("Content-Type", "application/json")

	client := new(http.Client)
	resp, err := client.Do(req)
	if err != nil {
		return "", -1, &ZabbixError{Msg: "Error while API request. (user.login)", Err: err}
	}

	// expected result
	// {"jsonrpc":"2.0","result":"057466f9a6cb65b3d57d9460cc792b9b","id":1}
	byteArray, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	logger.T("Response", redactJSONSecrets(byteArray, true))

	// parse JSON
	var decode_data authenticateResult
	if err := json.Unmarshal(byteArray, &decode_data); err != nil {
		return "", -1, err
	}

	// check authorize success
	if decode_data.Error.Code != 0 {
		return "", -1, fmt.Errorf("login failed: error %d %s", decode_data.Error.Code, decode_data.Error.Data)
	}

	// 表示
	// logger.D(decode_data.Result)
	return decode_data.Result, 0, nil
}
