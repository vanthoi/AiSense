package web

import (
	"regexp"
	"strconv"
)

// The kind of a device, guessed from its name for the picture on the map. A
// person can say otherwise. The order counts: "xiaomi-camera" is no phone.
var kinds = []struct {
	kind string
	name *regexp.Regexp
}{
	// What carries the network: access points, routers, switches.
	{"network", regexp.MustCompile(`(?i)^(eap|uap|usw|cap)[-0-9]|archer|router|deco[-_ ]|unifi|(^|[-_ ])(switch|ap)([-_ ]|$)`)},
	{"tv", regexp.MustCompile(`(?i)tivi|(^|[-_ ])(smart|android|apple|lg)?[-_ ]?tv([-_ 0-9]|$)|chromecast|firestick|bravia`)},
	{"iot", regexp.MustCompile(`(?i)(^|[-_ ])(ip)?cam|camera|^esp[-_0-9]|tasmota|shelly|tuya|sonoff|plug|printer|may-?in|roomba|robot|sensor|ezviz|zhimi|airp|washer|dishwasher|may-?giat|fridge|mxchip|^(nvr|dvr|hik|dahua|brn|npi)`)},
	{"phone", regexp.MustCompile(`(?i)iphone|ipad|android|phone|(^|[-_ ])s2[0-9]([-_ ]|$)|ultra|galaxy|redmi|xiaomi|poco|oppo|vivo|realme|pixel|huawei|honor|dien-?thoai|^sm-`)},
	{"computer", regexp.MustCompile(`(?i)desktop|laptop|(^|[-_ ])pc([-_ 0-9]|$)|macbook|imac|windows|ubuntu|thinkpad|may-?tinh|server|(^|[-_ ])nas([-_ ]|$)`)},
}

// What the maker of the network part says, when the name says nothing.
var makers = []struct {
	kind string
	name *regexp.Regexp
}{
	{"network", regexp.MustCompile(`(?i)tp-link|ubiquiti|mikrotik|tenda|totolink|ruijie|aruba|cisco|netgear|mercusys`)},
	{"iot", regexp.MustCompile(`(?i)ai-link|mxchip|bsh |tuya|espressif|hikvision|dahua|ezviz|imou|sonoff|itead|shelly|broadlink|yeelight|roborock|ecovacs|midea|gree |reolink|bouffalo|beken|realtek semi.*iot`)},
	{"phone", regexp.MustCompile(`(?i)apple|samsung|xiaomi|oppo|vivo mobile|realme|oneplus|huawei device|honor device|motorola mobility`)},
	{"computer", regexp.MustCompile(`(?i)^intel|dell|hewlett|^hp |lenovo|micro-star|giga-byte|asustek|vmware|raspberry|synology|qnap`)},
}

var kindNames = []string{"computer", "phone", "tv", "iot", "network", "other"}

func guessKind(name, mac, vendor string) string {
	for _, k := range kinds {
		if k.name.MatchString(name) {
			return k.kind
		}
	}
	for _, k := range makers {
		if k.name.MatchString(vendor) {
			return k.kind
		}
	}
	// A made-up hardware address is what phones use to stay unknown.
	if len(mac) > 2 {
		if first, err := strconv.ParseUint(mac[:2], 16, 8); err == nil && first&2 != 0 {
			return "phone"
		}
	}
	return "other"
}
