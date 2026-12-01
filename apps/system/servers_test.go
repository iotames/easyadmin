package system

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/iotames/easyadmin/infra/credential"
)

func newServerTestSystem(t *testing.T, key string) *System {
	t.Helper()
	d := openTestDB(t)
	m, err := New(d, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.credentialKey = &key
	m.sys.servers = NewServerService(m.sys.store, func() string { return key })
	return m.sys
}

func serverBody() credential.Input {
	return credential.Input{Name: "srv-1", ConnectType: credential.ConnectDirect, Host: "127.0.0.1",
		Port: 1, Username: "root", AuthType: credential.AuthPassword, Password: "secret-pw", PasswordSet: true}
}

func TestServerCreateListNoSecretLeak(t *testing.T) {
	s := newServerTestSystem(t, "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA=")
	in := serverBody()
	sv, err := s.servers.Create(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if sv.ID == 0 || !sv.HasPassword {
		t.Fatalf("创建结果异常: %+v", sv)
	}
	brief := serverBrief(sv)
	raw, _ := json.Marshal(brief)
	if strings.Contains(string(raw), "secret-pw") || strings.Contains(string(raw), "password_enc") {
		t.Fatalf("API 输出泄露凭据: %s", raw)
	}
	servers, err := s.servers.List(t.Context())
	if err != nil || len(servers) != 1 {
		t.Fatalf("列表异常: %v %v", servers, err)
	}
}

func TestServerCreateRejectsInvalid(t *testing.T) {
	s := newServerTestSystem(t, "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA=")
	in := serverBody()
	in.Host = "" // 直连模式缺主机
	if _, err := s.servers.Create(t.Context(), in); err == nil {
		t.Fatal("缺主机应被拒绝")
	}
}

func TestServerUpdateKeepsPasswordAndSwitchAuth(t *testing.T) {
	s := newServerTestSystem(t, "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA=")
	sv, err := s.servers.Create(t.Context(), serverBody())
	if err != nil {
		t.Fatal(err)
	}
	// 未提交密码：保持原密文
	upd := serverBody()
	upd.Password = ""
	upd.PasswordSet = false
	got, err := s.servers.Update(t.Context(), sv.ID, upd)
	if err != nil {
		t.Fatal(err)
	}
	if !got.HasPassword {
		t.Fatal("未提交密码应保持原密文")
	}
	// 切换 key 认证：密码密文清除
	upd2 := serverBody()
	upd2.AuthType = credential.AuthKey
	upd2.KeyPath = "/home/deploy/.ssh/id_ed25519"
	upd2.Password = ""
	got, err = s.servers.Update(t.Context(), sv.ID, upd2)
	if err != nil {
		t.Fatal(err)
	}
	if got.HasPassword {
		t.Fatal("切换 key 认证后应清除密码密文")
	}
}

func TestServerTestConnectionFailsClosed(t *testing.T) {
	s := newServerTestSystem(t, "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA=")
	sv, err := s.servers.Create(t.Context(), serverBody())
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.servers.TestConnection(t.Context(), sv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.OK {
		t.Fatal("127.0.0.1:1 连接测试不应成功")
	}
	if result.Error == "" {
		t.Fatal("失败结果应带脱敏错误说明")
	}
	got, err := s.servers.Get(t.Context(), sv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LastTestOK {
		t.Fatal("测试结论应落库为失败")
	}
}

func TestServerDelete(t *testing.T) {
	s := newServerTestSystem(t, "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA=")
	sv, err := s.servers.Create(t.Context(), serverBody())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.servers.Delete(t.Context(), sv.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.servers.Get(t.Context(), sv.ID); err == nil {
		t.Fatal("删除后应查不到")
	}
}

func TestServerHandlerNoAuthKey(t *testing.T) {
	s := newServerTestSystem(t, "")
	in := serverBody()
	if _, err := s.servers.Create(t.Context(), in); err == nil {
		t.Fatal("未配置加密密钥时密码模式应失败")
	}
}
