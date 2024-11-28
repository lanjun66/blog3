package core

import (
	"fmt"
	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
	"github.com/sirupsen/logrus"
	ipUtils "server/utils/ip"
	"strings"
)

var searcher *xdb.Searcher

// 通过 IP2Region 库查询 IP 地址的地理信息
func InitIPDB() {
	var dbPath = "static/ip2region.xdb"
	_searcher, err := xdb.NewWithFileOnly(dbPath)
	if err != nil {
		logrus.Fatalf("ip地址数据库加载失败 %v", err)
		return
	}
	searcher = _searcher
}

// GetIpAddr 根据ip获得Ip地址
func GetIpAddr(ip string) (addr string) {
	if ipUtils.HasLocalIpAddr(ip) {
		return "内网"
	}
	region, err := searcher.SearchByStr(ip)
	if err != nil {
		logrus.Debugf("错误的Ip地址%s", ip)
		return "错误地址"
	}
	_addrList := strings.Split(region, "|")
	if len(_addrList) != 5 {
		logrus.Debugf("异常的Ip地址%s", ip)
		return "未知地址"
	}
	// addrList 分成 5 个部分: 国家、0、省份、市、运营商
	country := _addrList[0]
	province := _addrList[2]
	city := _addrList[3]

	if province != "0" && city != "0" {
		return fmt.Sprintf("%s.%s", province, city)
	}

	if country != "0" && province != "0" {
		return fmt.Sprintf("%s.%s", country, city)
	}

	if country != "0" {
		return country
	}

	return region
}
