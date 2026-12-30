package activity

import "strings"

// Apps by the names their servers go by. A name counts for the app when it is
// one of these or below one.
var apps = map[string]string{}

func init() {
	for app, names := range map[string]string{
		"YouTube":     "youtube.com youtu.be googlevideo.com ytimg.com youtubei.googleapis.com",
		"Facebook":    "facebook.com facebook.net fbcdn.net fb.com fbsbx.com fbpigeon.com",
		"Messenger":   "messenger.com",
		"Instagram":   "instagram.com cdninstagram.com",
		"WhatsApp":    "whatsapp.com whatsapp.net",
		"TikTok":      "tiktok.com tiktokcdn.com tiktokv.com byteoversea.com ibytedtos.com muscdn.com tiktokcdn-us.com ttwstatic.com ibyteimg.com byteimg.com",
		"Zalo":        "zalo.me zaloapp.com zadn.vn zdn.vn zalopay.vn zaloplatforms.com",
		"Shopee":      "shopee.vn shopee.com shopeemobile.com susercontent.com",
		"Lazada":      "lazada.vn lazada.com slatic.net",
		"Netflix":     "netflix.com nflxvideo.net nflximg.net nflxso.net",
		"Spotify":     "spotify.com scdn.co spotifycdn.com",
		"Telegram":    "telegram.org t.me telegram.me",
		"X":           "twitter.com x.com twimg.com",
		"Discord":     "discord.com discordapp.com discord.gg discordapp.net",
		"Zoom":        "zoom.us",
		"Steam":       "steampowered.com steamcommunity.com steamcontent.com",
		"Twitch":      "twitch.tv ttvnw.net",
		"Roblox":      "roblox.com rbxcdn.com",
		"Garena":      "garena.com garena.vn",
		"Xiaomi":      "mi.com xiaomi.com miui.com xiaomi.net xiaomi.cn mi-img.com micloud.xiaomi.net",
		"Microsoft":   "microsoft.com windows.com windowsupdate.com office.com live.com office365.com microsoftonline.com windows.net azureedge.net msftncsi.com msftconnecttest.com msedge.net office.net skype.com bing.com msn.com",
		"Apple":       "apple.com icloud.com mzstatic.com aaplimg.com cdn-apple.com apple-dns.net icloud-content.com apple-cloudkit.com itunes.com me.com",
		"Google":      "google.com googleapis.com gstatic.com googleusercontent.com google.com.vn gvt1.com gvt2.com gvt3.com googletagmanager.com google-analytics.com doubleclick.net googlesyndication.com googleadservices.com ggpht.com 1e100.net app-measurement.com crashlytics.com",
		"Avast":       "avast.com avcdn.net",
		"Samsung":     "samsung.com samsungcloud.com samsungapps.com samsungosp.com samsungqbe.com samsungacr.com",
		"Huawei":      "huawei.com hicloud.com dbankcloud.com",
		"OPPO":        "oppo.com heytapmobi.com heytapdl.com",
		"vivo":        "vivo.com vivoglobal.com",
		"Sony":        "sony.com sony.net sony.tv sony.jp sony.co.jp sonyentertainmentnetwork.com sonymobile.com",
		"LG":          "lg.com lgtvsdp.com lgappstv.com",
		"GitHub":      "github.com githubusercontent.com",
		"LinkedIn":    "linkedin.com licdn.com",
		"Pinterest":   "pinterest.com pinimg.com",
		"Wikipedia":   "wikipedia.org wikimedia.org",
		"Canva":       "canva.com",
		"Binance":     "binance.com bnbstatic.com",
		"TradingView": "tradingview.com",
		"Kaspersky":   "kaspersky.com",
		"Epic Games":  "epicgames.com",
		"PlayStation": "playstation.com playstation.net",
		"NVIDIA":      "nvidia.com",
		"Intel":       "intel.com",
		"HP":          "hp.com",
		"Dell":        "dell.com",
		"Lenovo":      "lenovo.com",
		"Snapchat":    "snapchat.com sc-cdn.net",
		"Viber":       "viber.com",
		"LINE":        "line.me line-scdn.net",
		"WeChat":      "wechat.com weixin.qq.com",
		"Dropbox":     "dropbox.com dropboxapi.com",
		"PayPal":      "paypal.com paypalobjects.com",
		"Ubuntu":      "ubuntu.com canonical.com snapcraft.io",
		"Android":     "android.com",
		"Firefox":     "mozilla.org mozilla.com mozilla.net firefox.com",
		"Opera":       "opera.com",
		"Brave":       "brave.com",
		"ChatGPT":     "openai.com chatgpt.com",
		"Tuya":        "tuya.com tuyacn.com tuyaus.com tuyaeu.com tuyain.com iot-dns.com",
		"Cloudflare":  "cloudflare.com",
		"TP-Link":     "tp-link.com tplinkcloud.com tplinkra.com tplinknbu.com",
		"Bosch":       "bosch.com bosch-home.com home-connect.com",
		"Ubiquiti":    "ui.com ubnt.com unifi-ai.com",
		"ASUS":        "asus.com asus.com.cn",
		"MediaTek":    "mediatek.com",
		"Espressif":   "espressif.com",
		"Amazon":      "amazon.com amazonaws.com cloudfront.net primevideo.com media-amazon.com",
		"Baidu":       "baidu.com bdstatic.com",
		"Alibaba":     "alibaba.com alicdn.com aliyun.com aliyuncs.com",
		"AliExpress":  "aliexpress.com aliexpress-media.com",
		"Claude":      "claude.ai anthropic.com",
	} {
		for _, n := range strings.Fields(names) {
			apps[n] = app
		}
	}
}

// Endings under which anyone may register, two labels long.
var double = map[string]bool{}

func init() {
	for _, s := range strings.Fields("com.vn net.vn org.vn edu.vn gov.vn co.uk org.uk ac.uk com.au net.au co.jp ne.jp or.jp com.cn net.cn com.tw com.hk com.sg com.my co.th in.th co.kr co.id co.in com.br com.ar com.tr com.mx co.nz co.za") {
		double[s] = true
	}
}

// Site is the app a name belongs to, else the domain it is part of; "" for names
// of the local network and the like.
func Site(name string) string {
	l := strings.Split(name, ".")
	if len(l) < 2 {
		return ""
	}
	switch l[len(l)-1] {
	case "arpa", "local", "lan", "home", "internal", "localdomain", "invalid", "test":
		return ""
	}
	for i := range len(l) - 1 {
		if app := apps[strings.Join(l[i:], ".")]; app != "" {
			return app
		}
	}
	n := 2
	if len(l) > 2 && double[strings.Join(l[len(l)-2:], ".")] {
		n = 3
	}
	return strings.Join(l[len(l)-n:], ".")
}
