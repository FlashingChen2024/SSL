package apply

import (
	"ALLinSSL/backend/internal/access"
	"ALLinSSL/backend/internal/cert"
	"ALLinSSL/backend/internal/cert/apply/http01provider"
	"ALLinSSL/backend/public"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/log"
	"github.com/go-acme/lego/v4/registration"
)

var AlgorithmMap = map[string]certcrypto.KeyType{
	"RSA2048": certcrypto.RSA2048,
	"RSA3072": certcrypto.RSA3072,
	"RSA4096": certcrypto.RSA4096,
	"RSA8192": certcrypto.RSA8192,
	"EC256":   certcrypto.EC256,
	"EC384":   certcrypto.EC384,
}

var CADirURLMap = map[string]string{
	"Let's Encrypt": "https://acme-v02.api.letsencrypt.org/directory",
	"zerossl":       "https://acme.zerossl.com/v2/DV90",
	"google":        "https://dv.acme-v02.api.pki.goog/directory",
	"sslcom":        "https://acme.ssl.com/sslcom-dv-rsa",
	"sslcom-rsa":    "https://acme.ssl.com/sslcom-dv-rsa",
	"sslcom-ecc":    "https://acme.ssl.com/sslcom-dv-ecc",
	"buypass":       "https://api.buypass.com/acme/directory",
	"litessl":       "https://acme.litessl.com/acme/v2/directory",
}

func GetSqlite() (*public.Sqlite, error) {
	s, err := public.NewSqlite("data/accounts.db", "")
	if err != nil {
		return nil, err
	}
	s.TableName = "accounts"
	return s, nil
}

func GetZeroSSLEabFromEmail(email string, httpClient *http.Client) (map[string]any, error) {
	APIPath := "https://api.zerossl.com/acme/eab-credentials-email"
	data := map[string]any{
		"email": email,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", APIPath, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取ZeroSSL EAB信息失败，状态码：%d", resp.StatusCode)
	}
	var result map[string]any
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, fmt.Errorf("解析ZeroSSL EAB信息失败：%v", err)
	}
	if result["eab_kid"] == nil || result["eab_hmac_key"] == nil {
		return nil, fmt.Errorf("ZeroSSL EAB信息不完整，缺少kid或hmacEncoded")
	}
	return map[string]any{
		"Kid":         result["eab_kid"],
		"HmacEncoded": result["eab_hmac_key"],
	}, nil
}

func GetEabFromBt(email string, httpClient *http.Client) (map[string]any, error) {
	APIPath := "https://www.bt.cn/api/v3/litessl/eab"
	data := map[string]any{
		"email": email,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", APIPath, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取BT EAB信息失败，状态码：%d", resp.StatusCode)
	}
	var result map[string]any
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, fmt.Errorf("解析BT EAB信息失败：%v", err)
	}
	res, ok := result["res"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("BT EAB信息格式错误，缺少res字段")
	}
	data, ok = res["data"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("BT EAB信息格式错误，缺少data字段")
	}
	if data["eab_kid"] == nil || data["eab_mac_key"] == nil {
		return nil, fmt.Errorf("BT EAB信息不完整，缺少kid或hmacEncoded")
	}
	return map[string]any{
		"Kid":         data["eab_kid"],
		"HmacEncoded": data["eab_mac_key"],
	}, nil
}

func getEABFromAccData(accData map[string]any, eabData *map[string]any) bool {
	if accData == nil {
		return false
	}
	kid := accData["Kid"]
	hmac := accData["HmacEncoded"]
	if kid != nil && hmac != nil {
		*eabData = map[string]any{
			"Kid":         kid,
			"HmacEncoded": hmac,
		}
		return true
	}
	return false
}

func GetAcmeClient(email, algorithm, eabId, ca string, httpClient *http.Client, logger *public.Logger) (*lego.Client, error) {
	var (
		eabData map[string]any
		err     error
	)
	switch eabId {
	case "":
		if ca == "" || ca == "letsencrypt" {
			ca = "Let's Encrypt"
		}
	case "let":
		ca = "Let's Encrypt"
	case "buy", "buypass":
		ca = "buypass"
	default:
		eabData, err = access.GetEAB(eabId)
		if err != nil {
			return nil, err
		}
		if eabData == nil {
			return nil, fmt.Errorf("未找到EAB信息")
		}
		if eabData["Kid"] == nil {
			return nil, fmt.Errorf("Kid不能为空")
		}
		if eabData["HmacEncoded"] == nil {
			return nil, fmt.Errorf("HmacEncoded不能为空")
		}
		ca = eabData["ca"].(string)
	}

	CADirURL := CADirURLMap[ca]
	if ca == "sslcom" {
		if algorithm == "EC256" || algorithm == "EC384" {
			CADirURL = CADirURLMap["sslcom-ecc"]
		} else {
			CADirURL = CADirURLMap["sslcom-rsa"]
		}
	}
	db, err := GetSqlite()
	var accData map[string]any
	if err != nil {
		logger.Debug("获取数据库连接失败", err)
		if ca != "Let's Encrypt" && ca != "zerossl" && ca != "buypass" {
			return nil, fmt.Errorf("当前CA【%s】 需要从数据库获取预设账号，但是连接数据库失败，请稍后重试，err:%w", ca, err)
		}
	} else {
		defer db.Close()
		accData, err = GetAccount(db, email, ca)
		if err != nil || accData == nil {
			logger.Debug("获取acme账号信息失败")
			if ca != "Let's Encrypt" && ca != "zerossl" && ca != "buypass" && ca != "litessl" {
				return nil, fmt.Errorf("未找到%s账号信息，请先在账号管理中添加%s账号, email:%s", ca, ca, email)
			}
		}
		if CADirURL == "" {
			accCADirURL, ok := accData["CADirURL"].(string)
			if !ok || accCADirURL == "" {
				logger.Debug("未找到此CA的请求地址")
				return nil, fmt.Errorf("未找到CA【%s】请求地址，请先在账号管理中检查%s账号, email:%s", ca, ca, email)
			}
			CADirURL = accCADirURL
		}
	}
	user := GetAcmeUser(email, logger, accData)
	config := lego.NewConfig(user)
	config.Certificate.KeyType = AlgorithmMap[algorithm]
	config.CADirURL = CADirURL
	config.Certificate.Timeout = time.Duration(60) * time.Second
	if httpClient != nil {
		config.HTTPClient = httpClient
	}
	client, err := lego.NewClient(config)
	if err != nil {
		return nil, err
	}
	if user.Registration == nil {
		logger.Debug("正在注册账号：" + email)
		if eabData == nil {
			// 走新的逻辑，eab已合并到账号中
			if !getEABFromAccData(accData, &eabData) {
				switch ca {
				case "zerossl":
					eabData, err = GetZeroSSLEabFromEmail(email, httpClient)
					if err != nil {
						return nil, fmt.Errorf("获取ZeroSSL EAB信息失败: %v", err)
					}
				case "litessl":
					eabData, err = GetEabFromBt(email, httpClient)
					if err != nil {
						return nil, fmt.Errorf("获取LiteSSL EAB信息失败: %v", err)
					}
				case "sslcom", "google":
					return nil, fmt.Errorf("未找到EAB信息，请在账号管理中添加%s账号", ca)
				}
			}
		}
		var (
			reg              *registration.Resource
			Kid, HmacEncoded string
		)
		if eabData != nil {
			Kid = eabData["Kid"].(string)
			HmacEncoded = eabData["HmacEncoded"].(string)
		}
		if Kid != "" && HmacEncoded != "" {
			Kid := eabData["Kid"].(string)
			HmacEncoded := eabData["HmacEncoded"].(string)
			reg, err = client.Registration.RegisterWithExternalAccountBinding(registration.RegisterEABOptions{
				TermsOfServiceAgreed: true,
				Kid:                  Kid,
				HmacEncoded:          HmacEncoded,
			})
		} else {
			reg, err = client.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true})
		}
		if err != nil {
			return nil, err
		}
		user.Registration = reg

		err = SaveUserToDB(db, user, ca)
		if err != nil {
			logger.Debug("acme账号注册成功，但保存到数据库失败", err)
		}
		logger.Debug("acme账号注册并保存成功")
	}
	return client, nil
}

func GetCert(runId string, domainArr []string, endDay int, logger *public.Logger) (map[string]any, error) {
	if runId == "" {
		return nil, fmt.Errorf("参数错误：_runId")
	}
	s, err := public.NewSqlite("data/data.db", "")
	if err != nil {
		return nil, err
	}
	s.TableName = "workflow_history"
	defer s.Close()
	// 查询 workflowId
	wh, err := s.Where("id=?", []interface{}{runId}).Select()
	if err != nil {
		return nil, err
	}
	if len(wh) <= 0 {
		return nil, fmt.Errorf("未获取到对应的workflowId")
	}
	s.TableName = "cert"
	certs, err := s.Where("workflow_id=?", []interface{}{wh[0]["workflow_id"]}).Select()
	if err != nil {
		return nil, err
	}
	if len(certs) <= 0 {
		return nil, fmt.Errorf("未获取到当前工作流下的证书")
	}
	layout := "2006-01-02 15:04:05"
	var maxDays float64
	var maxItem map[string]any
	for i := range certs {
		if !public.ContainsAllIgnoreBRepeats(strings.Split(certs[i]["domains"].(string), ","), domainArr) {
			continue
		}
		endTimeStr, ok := certs[i]["end_time"].(string)
		if !ok {
			continue
		}
		endTime, err := time.Parse(layout, endTimeStr)
		if err != nil {
			continue
		}
		diff := endTime.Sub(time.Now()).Hours() / 24
		if diff > maxDays {
			maxDays = diff
			maxItem = certs[i]
		}
	}
	if maxItem == nil {
		return nil, fmt.Errorf("未获取到对应的证书")
	}
	if int(maxDays) <= endDay {
		return nil, fmt.Errorf("证书已过期或即将过期，剩余天数：%d 小于%d天", int(maxDays), endDay)
	}
	// 证书未过期，直接返回
	logger.Debug(fmt.Sprintf("上次证书申请成功,域名：%s，剩余天数：%d 大于%d天，已跳过申请复用此证书", maxItem["domains"], int(maxDays), endDay))
	return map[string]any{
		"cert":       maxItem["cert"],
		"key":        maxItem["key"],
		"issuerCert": maxItem["issuer_cert"],
		"skip":       true,
	}, nil
}

func Apply(cfg map[string]any, logger *public.Logger) (map[string]any, error) {
	log.Logger = logger.GetLogger()
	var err error
	email, ok := cfg["email"].(string)
	if !ok {
		return nil, fmt.Errorf("参数错误：email")
	}
	domains, ok := cfg["domains"].(string)
	if !ok {
		return nil, fmt.Errorf("参数错误：domains")
	}
	// HTTP-01 验证不需要 provider，但保留参数以兼容现有配置
	_, _ = cfg["provider"]
	// providerStr, ok := cfg["provider"].(string)
	// if !ok {
	// 	return nil, fmt.Errorf("参数错误：provider")
	// }
	endDay := 30
	switch v := cfg["end_day"].(type) {
	case float64:
		endDay = int(v)
	case int:
		endDay = v
	case string:
		if v != "" {
			endDay, err = strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("参数错误：end_day")
			}
		}
	case int64:
		endDay = int(v)
	}
	algorithm, ok := cfg["algorithm"].(string)
	if !ok {
		algorithm = "RSA2048"
	}
	var httpClient *http.Client
	proxy, ok := cfg["proxy"].(string)
	if ok && proxy != "" {
		// 构建代理 HTTP 客户端
		proxyURL, err := url.Parse(proxy) // 替换为你的代理地址
		if err != nil {
			return nil, fmt.Errorf("无效的代理地址: %v", err)
		}
		httpClient = &http.Client{
			Transport: &http.Transport{
				Proxy:             http.ProxyURL(proxyURL),
				TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
				DisableKeepAlives: true,
			},
			Timeout: 30 * time.Second,
		}
	}
	var eabId string
	switch v := cfg["eabId"].(type) {
	case float64:
		eabId = strconv.Itoa(int(v))
	case string:
		eabId = v
	default:
		eabId = ""
	}
	ca, ok := cfg["ca"].(string)
	if !ok {
		ca = ""
	}

	// HTTP-01 验证不需要以下参数，但保留以兼容现有配置
	_, _ = cfg["provider_id"]
	// var providerID string
	// switch v := cfg["provider_id"].(type) {
	// case float64:
	// 	providerID = strconv.Itoa(int(v))
	// case string:
	// 	providerID = v
	// default:
	// 	return nil, fmt.Errorf("参数错误：provider_id")
	// }
	_, _ = cfg["name_server"]
	// var NameServers []string
	// if cfg["name_server"] == nil {
	// 	NameServers = []string{
	// 		"8.8.8.8:53",
	// 		"1.1.1.1:53",
	// 	}
	// } else {
	// 	if nameServerStr, ok := cfg["name_server"].(string); ok {
	// 		NameServers = strings.Split(nameServerStr, ",")
	// 		for i := range NameServers {
	// 			NameServers[i] = strings.TrimSpace(NameServers[i])
	// 		}
	// 	} else {
	// 		return nil, fmt.Errorf("参数错误：name_server")
	// 	}
	// }

	_, _ = cfg["skip_check"]
	// var skipCheck bool
	// ... skipCheck logic ...

	_, _ = cfg["ignore_check"]
	// var ignoreCheck bool
	// ... ignoreCheck logic ...

	_, _ = cfg["close_cname"]
	// var closeCname bool
	// ... closeCname logic ...

	_, _ = cfg["max_wait"]
	// var maxWait time.Duration
	// ... maxWait logic ...

	domainArr := strings.Split(domains, ",")
	for i := range domainArr {
		domainArr[i] = strings.TrimSpace(domainArr[i])
	}

	// 获取上次申请的证书
	runId, ok := cfg["_runId"].(string)
	if !ok {
		return nil, fmt.Errorf("参数错误：_runId")
	}
	certData, err := GetCert(runId, domainArr, endDay, logger)
	if err != nil {
		logger.Debug("未获取到符合条件的本地证书:" + err.Error())
	} else {
		return certData, nil
	}
	logger.Debug("正在申请证书，域名: " + domains)
	logger.Debug("使用 HTTP-01 验证方式申请证书")
	// 创建 ACME 客户端
	client, err := GetAcmeClient(email, algorithm, eabId, ca, httpClient, logger)
	if err != nil {
		return nil, err
	}

	// HTTP-01 验证
	// 获取全局 HTTP-01 验证提供者
	http01Provider := http01provider.GetGlobalProvider()
	err = client.Challenge.SetHTTP01Provider(http01Provider)
	if err != nil {
		return nil, fmt.Errorf("设置 HTTP-01 验证提供者失败: %v", err)
	}

	logger.Debug("HTTP-01 验证提供者已设置，ACME 服务器将访问 http://<domain>/.well-known/acme-challenge/<token> 进行验证")

	// fmt.Println(strings.Split(domains, ","))
	request := certificate.ObtainRequest{
		Domains: domainArr,
		Bundle:  true,
	}

	certObj, err := client.Certificate.Obtain(request)
	if err != nil {
		return nil, err
	}

	certStr := string(certObj.Certificate)
	keyStr := string(certObj.PrivateKey)
	issuerCertStr := string(certObj.IssuerCertificate)

	// 保存证书和私钥
	data := map[string]any{
		"cert":       certStr,
		"key":        keyStr,
		"issuerCert": issuerCertStr,
	}

	_, err = cert.SaveCert("workflow", keyStr, certStr, issuerCertStr, runId)
	if err != nil {
		return nil, err
	}
	return data, nil
}
