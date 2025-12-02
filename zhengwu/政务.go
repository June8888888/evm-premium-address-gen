package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
)

type RequestData1 struct {
	CardType string `json:"cardtype"`
	CardID   string `json:"cardid"`
	Name     string `json:"name"`
	CardNo   string `json:"cardNo"`
}

type Response1 struct {
	AppCode string `json:"appcode"`
	Msg     string `json:"msg"`
	Map     struct {
		Data PersonalInfo `json:"data"`
	} `json:"map"`
}

type PersonalInfo struct {
	Name        string `json:"name"`
	Sex         string `json:"sex"`
	Birth       string `json:"birth"`
	Nationality string `json:"nationality"`
	Address     string `json:"addreesPer"`
	Phone       string `json:"phone"`
	CardType    string `json:"cardType"`
	CardNo      string `json:"cardNo"`
	Photo       string `json:"photo"`
	Nation      string `json:"nation"`
	Occupation  string `json:"occupation"`
	Tel         string `json:"tel"`
	EmAddress   string `json:"emAddress"`
}

type RequestData2 struct {
	FileUrl string `json:"fileUrl"`
}

type Response2 struct {
	AppCode string `json:"appcode"`
	Msg     string `json:"msg"`
	Map     struct {
		Data string `json:"data"`
	} `json:"map"`
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("请输入身份证信息：")
	fmt.Print("身份证号码: ")
	cardID, _ := reader.ReadString('\n')
	cardID = strings.TrimSpace(cardID)

	fmt.Print("姓名: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	req1 := RequestData1{
		CardType: "1",
		CardID:   cardID,
		Name:     name,
		CardNo:   "1",
	}

	fmt.Printf("使用默认参数 - 证件类型: %s, 卡号: %s\n", req1.CardType, req1.CardNo)
	fmt.Println("正在获取个人信息...")

	// -------------------------
	// 第一个请求
	// -------------------------
	url1 := "https://fuwu.rsj.beijing.gov.cn/bjdkhy/api3/api/ggfw-server-msk/personapply/GetQylChildInfo"
	body1, _ := json.Marshal(req1)

	req, _ := http.NewRequest("POST", url1, bytes.NewBuffer(body1))
	setHeaders(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("网络错误:", err)
		return
	}
	defer resp.Body.Close()

	respData1, _ := ioutil.ReadAll(resp.Body)
	var result1 Response1
	json.Unmarshal(respData1, &result1)

	fmt.Printf("第一个请求响应: %s - %s\n", result1.AppCode, result1.Msg)

	if result1.AppCode != "0" {
		fmt.Println("获取个人信息失败")
		return
	}

	person := result1.Map.Data
	printPersonalInfo(person)

	if person.Photo == "" {
		fmt.Println("未找到图片URL")
		return
	}

	fmt.Println("照片URL:", person.Photo)
	fmt.Println("正在获取图片数据...")

	// -------------------------
	// 第二个请求 获取 base64 图片
	// -------------------------
	req2 := RequestData2{FileUrl: person.Photo}
	body2, _ := json.Marshal(req2)

	url2 := "https://fuwu.rsj.beijing.gov.cn/bjdkhy/api3/api/ggfw-server-msk/personapply/getBase64"
	reqB, _ := http.NewRequest("POST", url2, bytes.NewBuffer(body2))
	setHeaders(reqB)

	resp2, err := client.Do(reqB)
	if err != nil {
		fmt.Println("网络错误:", err)
		return
	}
	defer resp2.Body.Close()

	respData2, _ := ioutil.ReadAll(resp2.Body)
	var result2 Response2
	json.Unmarshal(respData2, &result2)

	fmt.Printf("第二个请求响应: %s - %s\n", result2.AppCode, result2.Msg)

	if result2.AppCode != "0" {
		fmt.Println("获取图片失败")
		return
	}

	// 保存图片
	saveDir := "downloaded_images"
	os.MkdirAll(saveDir, 0755)

	filePath := fmt.Sprintf("%s/%s_%s.jpg", saveDir, name, cardID)
	err = saveBase64Image(result2.Map.Data, filePath)
	if err != nil {
		fmt.Println("保存图片失败:", err)
		return
	}

	fmt.Println("图片已保存到:", filePath)
	fmt.Println("操作完成！")
}

func setHeaders(req *http.Request) {
	req.Header.Set("Host", "fuwu.rsj.beijing.gov.cn")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("sec-ch-ua-platform", "\"Windows\"")
	req.Header.Set("sec-ch-ua", "\"Not?A_Brand\";v=\"8\", \"Chromium\";v=\"141\"")
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("Web-Tag", "PC")
	req.Header.Set("Access-Token", "163db41a-06ff-485f-9048-4c0ad1531abd")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Origin", "https://fuwu.rsj.beijing.gov.cn")
	req.Header.Set("X-Requested-With", "mark.via")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Referer", "https://fuwu.rsj.beijing.gov.cn/bjdkhy/ggfwwt/Personal/CardByAgent")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
}

func printPersonalInfo(p PersonalInfo) {
	fmt.Println("=====================================")
	fmt.Println("获取到的个人信息:")
	fmt.Println("=====================================")
	fmt.Println("姓名:", p.Name)
	fmt.Println("性别:", p.Sex)
	fmt.Println("出生日期:", p.Birth)
	fmt.Println("国籍:", p.Nationality)
	fmt.Println("户籍地址:", p.Address)
	fmt.Println("手机号:", p.Phone)
	fmt.Println("证件类型:", p.CardType)
	fmt.Println("证件号码:", p.CardNo)
	fmt.Println("照片URL:", p.Photo)
	fmt.Println("民族:", p.Nation)
	fmt.Println("职业:", p.Occupation)
	fmt.Println("固定电话:", p.Tel)
	fmt.Println("邮寄地址:", p.EmAddress)
	fmt.Println("=====================================")
}

func saveBase64Image(b64, filePath string) error {
	if strings.Contains(b64, ",") {
		b64 = strings.Split(b64, ",")[1]
	}

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return err
	}

	return ioutil.WriteFile(filePath, data, 0644)
}
