package pfsense

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/wg"
)

// rsaCert makes what pfSense makes: RSA keys in PKCS#8.
func rsaCert(t *testing.T, cn string, ca *x509.Certificate, signer *rsa.PrivateKey, use x509.ExtKeyUsage) (*x509.Certificate, *rsa.PrivateKey, string, string) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	x := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: cn}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(5, 0, 0), BasicConstraintsValid: true}
	parent, by := x, k
	if ca == nil {
		x.IsCA, x.KeyUsage = true, x509.KeyUsageCertSign|x509.KeyUsageCRLSign
	} else {
		parent, by = ca, signer
		x.KeyUsage, x.ExtKeyUsage = x509.KeyUsageDigitalSignature|x509.KeyUsageKeyEncipherment, []x509.ExtKeyUsage{use}
	}
	der, err := x509.CreateCertificate(rand.Reader, x, parent, &k.PublicKey, by)
	if err != nil {
		t.Fatal(err)
	}
	kb, _ := x509.MarshalPKCS8PrivateKey(k)
	c, _ := x509.ParseCertificate(der)
	b := func(typ string, d []byte) string {
		return base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: d}))
	}
	return c, k, b("CERTIFICATE", der), b("PRIVATE KEY", kb)
}

// phoneKey is the WireGuard key of the device in the sample.
var phoneKey string

func withVPN(t *testing.T) (string, map[string]string) {
	ca, caKey, caPEM, caKeyPEM := rsaCert(t, "office-ca", nil, nil, 0)
	_, _, srv, srvKey := rsaCert(t, "vpn.example.com", ca, caKey, x509.ExtKeyUsageServerAuth)
	_, _, an, anKey := rsaCert(t, "an.nguyen", ca, caKey, x509.ExtKeyUsageClientAuth)
	static := "-----BEGIN OpenVPN Static key V1-----\n" + strings.Repeat("00112233445566778899aabbccddeeff\n", 16) + "-----END OpenVPN Static key V1-----\n"
	server, phone, site := wg.NewPrivateKey(), wg.NewPrivateKey(), wg.NewPrivateKey()
	phonePub, _ := wg.PublicKey(phone)
	phoneKey = phone
	sitePub, _ := wg.PublicKey(site)
	x := `<?xml version="1.0"?>
<pfsense>
 <system><hostname>fw</hostname><user><name>admin</name></user></system>
 <interfaces>
  <wan><enable/><if>em0</if><descr>WAN</descr><ipaddr>198.51.100.2</ipaddr><subnet>24</subnet></wan>
  <lan><enable/><if>em1</if><descr>LAN</descr><ipaddr>192.168.1.1</ipaddr><subnet>24</subnet></lan>
  <opt1><enable/><if>ovpns1</if><descr>VPNIF</descr></opt1>
 </interfaces>
 <ca><refid>ca1</refid><crt>` + caPEM + `</crt><prv>` + caKeyPEM + `</prv></ca>
 <cert><refid>s1</refid><caref>ca1</caref><type>server</type><descr>server</descr><crt>` + srv + `</crt><prv>` + srvKey + `</prv></cert>
 <cert><refid>u1</refid><caref>ca1</caref><type>user</type><descr>An's laptop</descr><crt>` + an + `</crt><prv>` + anKey + `</prv></cert>
 <openvpn>
  <openvpn-server><vpnid>1</vpnid><mode>server_tls</mode><protocol>UDP4</protocol><local_port>1194</local_port><description>road</description><caref>ca1</caref><certref>s1</certref><tls>` + base64.StdEncoding.EncodeToString([]byte(static)) + `</tls><tls_type>crypt</tls_type><tunnel_network>10.8.0.0/24</tunnel_network><data_ciphers>AES-256-GCM,AES-128-GCM</data_ciphers><digest>SHA256</digest></openvpn-server>
  <openvpn-client><vpnid>2</vpnid><mode>p2p_tls</mode><protocol>UDP4</protocol><server_addr>branch.example.com</server_addr><server_port>1195</server_port><description>branch</description><caref>ca1</caref><certref>u1</certref><tls>` + base64.StdEncoding.EncodeToString([]byte(static)) + `</tls><tls_type>auth</tls_type></openvpn-client>
 </openvpn>
 <ipsec>
  <client><enable/><pool_address>10.99.0.0</pool_address><pool_netbits>24</pool_netbits></client>
  <mobilekey><ident>binh</ident><type>EAP</type><pre-shared-key>a-long-password</pre-shared-key></mobilekey>
  <phase1><ikeid>1</ikeid><iketype>ikev2</iketype><remote-gateway>203.0.113.9</remote-gateway><authentication_method>pre_shared_key</authentication_method><pre-shared-key>shared-secret-123</pre-shared-key><myid_type>myaddress</myid_type><peerid_type>peeraddress</peerid_type><lifetime>28800</lifetime><descr>head office</descr><encryption><item><encryption-algorithm><name>aes</name><keylen>256</keylen></encryption-algorithm><hash-algorithm>sha256</hash-algorithm><dhgroup>14</dhgroup></item></encryption></phase1>
  <phase2><ikeid>1</ikeid><mode>tunnel</mode><localid><type>lan</type></localid><remoteid><type>network</type><address>10.20.0.0</address><netbits>16</netbits></remoteid><pfsgroup>14</pfsgroup><lifetime>3600</lifetime></phase2>
  <phase1><ikeid>2</ikeid><iketype>ikev2</iketype><mobile/><authentication_method>eap-mschapv2</authentication_method><myid_type>fqdn</myid_type><myid_data>home.example.com</myid_data><descr>phones</descr></phase1>
 </ipsec>
 <installedpackages><wireguard>
  <tunnels><item><name>tun_wg0</name><enabled>yes</enabled><listenport>51820</listenport><privatekey>` + server + `</privatekey><addresses><row><address>10.6.0.1</address><mask>24</mask></row></addresses></item></tunnels>
  <peers>
   <item><tun>tun_wg0</tun><enabled>yes</enabled><descr>phone</descr><publickey>` + phonePub + `</publickey><allowedips><row><address>10.6.0.2</address><mask>32</mask></row></allowedips></item>
   <item><tun>tun_wg0</tun><enabled>yes</enabled><descr>shop</descr><endpoint>shop.example.com</endpoint><port>51820</port><publickey>` + sitePub + `</publickey><allowedips><row><address>10.6.0.3</address><mask>32</mask></row><row><address>192.168.30.0</address><mask>24</mask></row></allowedips></item>
  </peers>
 </wireguard></installedpackages>
 <filter><rule><type>pass</type><interface>openvpn</interface><source><any/></source><destination><any/></destination></rule></filter>
</pfsense>`
	return x, map[string]string{"wan": "if:wan", "lan": "if:lan"}
}

func TestImportVPN(t *testing.T) {
	x, choose := withVPN(t)
	if out := os.Getenv("PFSENSE_SAMPLE"); out != "" { // for a try on a test machine
		os.WriteFile(out, []byte(x), 0o600)
		os.WriteFile(out+".phone", []byte(phoneKey), 0o600)
	}
	f, err := Read([]byte(x))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range f.Ports(base()) {
		if p.Key == "opt1" {
			t.Error("the interface of a VPN is offered as a port")
		}
	}
	c, r, err := f.Import(base(), choose)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, n := range r.Notes {
		t.Log(n.Text, n.Args)
	}
	o := c.OpenVPN
	if !o.Enabled || o.Address != "10.8.0.1/24" || len(o.Users) != 1 || o.Users[0].CN != "an.nguyen" || o.Users[0].Access != "all" || o.TLSKey == "" {
		t.Fatalf("openvpn %v %s %+v", o.Enabled, o.Address, o.Users)
	}
	if _, users := compile.OpenVPNServer(c, "/ccd", nil); users["an.nguyen"] == "" {
		t.Error("no settings file under the certificate name")
	}
	// Importing the same file again changes nothing.
	again, _, err := f.Import(c, choose)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.OpenVPNClients) != 1 || again.OpenVPNClients[0].ID != c.OpenVPNClients[0].ID || len(again.IPsec.Tunnels) != 1 || len(again.VPN.Peers) != 1 || len(again.VPN.Sites) != 1 {
		t.Error("twice imported:", len(again.OpenVPNClients), len(again.IPsec.Tunnels), len(again.VPN.Peers), len(again.VPN.Sites))
	}
	// Somebody new gets a certificate of the imported authority.
	n := c.Clone()
	u := n.OpenVPN.Users[0]
	u.ID, u.Name, u.CN, u.Cert, u.Key, u.IP = "new1", "new", "", "", "", ""
	n.OpenVPN.Users = append(n.OpenVPN.Users, u)
	n.OpenVPN.Complete()
	if got := n.OpenVPN.Users[1]; got.Cert == "" || got.Key == "" {
		t.Error("no certificate for a new user under an RSA authority")
	}
	if len(c.OpenVPNClients) != 1 || !strings.Contains(c.OpenVPNClients[0].Profile, "key-direction 1") {
		t.Errorf("client %+v", c.OpenVPNClients)
	}
	p := c.IPsec.Tunnels
	if len(p) != 1 || p[0].Peer != "203.0.113.9" || p[0].Enc != "aes256" || p[0].DH != "modp2048" || p[0].Local[0] != "192.168.1.0/24" || p[0].Remote[0] != "10.20.0.0/16" {
		t.Errorf("ipsec %+v", p)
	}
	if m := c.IPsec.Mobile; !m.Enabled || m.Host != "home.example.com" || m.Network != "10.99.0.0/24" || len(m.Users) != 1 {
		t.Errorf("mobile %+v", m)
	}
	v := c.VPN
	if !v.Enabled || len(v.Peers) != 1 || v.Peers[0].PrivateKey != "" || v.Peers[0].SharedKey != "" || v.Peers[0].IP != "10.6.0.2" || len(v.Sites) != 1 || v.Sites[0].Networks[0] != "192.168.30.0/24" {
		t.Errorf("wireguard %v %+v %+v", v.Enabled, v.Peers, v.Sites)
	}
	if d := compile.VPN(c, nil); d == nil || len(d.Peers) != 2 {
		t.Error("both peers have to be on the device")
	}
}

// Two connections that pfSense calls by the same name are two connections.
func TestImportSameName(t *testing.T) {
	x, choose := withVPN(t)
	cut := func(open, end string) string {
		a := strings.Index(x, open)
		return x[a : a+strings.Index(x[a:], end)+len(end)]
	}
	p1, p2 := cut("<phase1><ikeid>1</ikeid>", "</phase1>"), cut("<phase2><ikeid>1</ikeid>", "</phase2>")
	second := strings.NewReplacer("<ikeid>1<", "<ikeid>3<", "203.0.113.9", "203.0.113.10", "10.20.0.0", "10.30.0.0").Replace(p1 + p2)
	ovc := cut("<openvpn-client>", "</openvpn-client>")
	x = strings.Replace(x, "</ipsec>", second+"</ipsec>", 1)
	x = strings.Replace(x, ovc, ovc+strings.Replace(ovc, "branch.example.com", "other.example.com", 1), 1)
	f, err := Read([]byte(x))
	if err != nil {
		t.Fatal(err)
	}
	c, _, err := f.Import(base(), choose)
	if err != nil {
		t.Fatal(err)
	}
	ids := func(c *config.Config) (s []string) {
		for _, p := range c.IPsec.Tunnels {
			s = append(s, p.ID+" "+p.Peer)
		}
		for _, o := range c.OpenVPNClients {
			s = append(s, o.ID)
		}
		return
	}
	if len(c.IPsec.Tunnels) != 2 || len(c.OpenVPNClients) != 2 {
		t.Fatal("lost one of two with the same name:", ids(c))
	}
	again, _, err := f.Import(c, choose)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids(c), ids(again)) {
		t.Error("twice imported:", ids(c), ids(again))
	}
}
