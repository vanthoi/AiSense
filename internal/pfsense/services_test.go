package pfsense

import (
	"slices"
	"testing"
)

const withServices = `<?xml version="1.0"?>
<pfsense>
 <system><hostname>fw</hostname><user><name>admin</name></user></system>
 <interfaces>
  <wan><enable/><if>em0</if><descr>WAN</descr><ipaddr>198.51.100.2</ipaddr><subnet>24</subnet></wan>
  <lan><enable/><if>em1</if><descr>LAN</descr><ipaddr>192.168.1.1</ipaddr><subnet>24</subnet></lan>
 </interfaces>
 <wol><wolentry><interface>lan</interface><mac>AA:BB:CC:00:00:01</mac><descr>nas</descr></wolentry></wol>
 <installedpackages><miniupnpd><config><enable>on</enable><enable_upnp>on</enable_upnp><ext_iface>wan</ext_iface><iface_array>lan</iface_array><permuser1>allow 1024-65535 192.168.1.0/24 1024-65535</permuser1><permdefault>on</permdefault></config></miniupnpd></installedpackages>
 <igmpproxy><igmpentry><ifname>wan</ifname><type>upstream</type><address>10.0.0.0/8</address></igmpentry><igmpentry><ifname>lan</ifname><type>downstream</type></igmpentry></igmpproxy>
 <shaper><queue><interface>wan</interface><enabled>on</enabled><bandwidth>50</bandwidth><bandwidthtype>Mb</bandwidthtype></queue><queue><interface>lan</interface><enabled>on</enabled><bandwidth>200</bandwidth><bandwidthtype>Mb</bandwidthtype></queue></shaper>
 <dnshaper><queue><name>kidsUp</name><bandwidth><item><bw>2000</bw><bwscale>Kb</bwscale></item></bandwidth><mask>srcaddress</mask></queue><queue><name>kidsDown</name><bandwidth><item><bw>10</bw><bwscale>Mb</bwscale></item></bandwidth></queue></dnshaper>
 <filter><rule><type>pass</type><interface>lan</interface><ipprotocol>inet</ipprotocol><source><address>192.168.1.60</address></source><destination><any/></destination><dnpipe>kidsUp</dnpipe><pdnpipe>kidsDown</pdnpipe><descr>kids</descr></rule></filter>
 <captiveportal><guests><enable/><interface>lan</interface><auth_method>none</auth_method><timeout>120</timeout><passthrumac><mac>aa:bb:cc:00:00:02</mac><action>pass</action></passthrumac><allowedip><ip>203.0.113.5</ip><sn>32</sn></allowedip></guests></captiveportal>
 <pppoes><pppoe><mode>server</mode><interface>lan</interface><localip>10.20.0.1</localip><remoteip>10.20.0.10</remoteip><pppoe_subnet>24</pppoe_subnet><n_pppoe_units>10</n_pppoe_units><username>an:cGFzcw==:</username></pppoe></pppoes>
</pfsense>`

func TestImportServices(t *testing.T) {
	f, err := Read([]byte(withServices))
	if err != nil {
		t.Fatal(err)
	}
	c, r, err := f.Import(base(), map[string]string{"wan": "if:wan", "lan": "if:lan"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, n := range r.Notes {
		t.Log(n.Text, n.Args)
	}
	if len(c.Wake) != 1 || c.Wake[0].MAC != "aa:bb:cc:00:00:01" {
		t.Errorf("wake %+v", c.Wake)
	}
	if !c.UPnP.IGD || !slices.Equal(c.UPnP.Interfaces, []string{"lan"}) || len(c.UPnP.Rules) != 1 || !c.UPnP.DefaultDeny {
		t.Errorf("upnp %+v", c.UPnP)
	}
	if c.IGMP.Upstream != "wan" || !slices.Equal(c.IGMP.Downstream, []string{"lan"}) {
		t.Errorf("igmp %+v", c.IGMP)
	}
	if len(c.Shaper) != 1 || c.Shaper[0].Up != 50 || c.Shaper[0].Down != 200 {
		t.Errorf("shaper %+v", c.Shaper)
	}
	if len(c.Limits) != 1 || c.Limits[0].Target != "192.168.1.60" || c.Limits[0].Up != 2 || c.Limits[0].Down != 10 {
		t.Errorf("limits %+v", c.Limits)
	}
	if !c.Portal.Enabled || !c.Portal.Accept || c.Portal.Hours != 2 || len(c.Portal.AllowMACs) != 1 || len(c.Portal.AllowTo) != 1 {
		t.Errorf("portal %+v", c.Portal)
	}
	if !c.PPPoEServer.Enabled || c.PPPoEServer.Address != "10.20.0.1/24" || c.PPPoEServer.Max != 10 {
		t.Errorf("pppoe %+v", c.PPPoEServer)
	}
}
