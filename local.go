package main

// Firefox on the panel's own server: asked by the installer and menu item 10.

import (
	"fmt"
	"net"
	"strings"
)

func localServer(st *Store) *Server {
	list, _ := st.Servers()
	for _, s := range list {
		if s.Local {
			return s
		}
	}
	return nil
}

func portBusy(p string) bool {
	l, err := net.Listen("tcp", ":"+p)
	if err != nil {
		return true
	}
	l.Close()
	return false
}

// localInstall asks for the domain, the Firefox login and the screen size,
// then installs Firefox on this server in the foreground.
func localInstall(st *Store) {
	sv := localServer(st)
	fmt.Println()
	fmt.Println("  " + gold(cBold+"Firefox on this server") + dim("  (Firefox + noVNC + nginx + SSL)"))
	fmt.Println()
	if st.Cfg.Port == 80 || st.Cfg.Port == 443 {
		fmt.Println("  " + cRed + "The panel uses port " + fmt.Sprint(st.Cfg.Port) + "; Firefox needs 80 and 443. Change the panel port first (menu 2)." + cReset)
		return
	}
	if sv == nil {
		sv = &Server{ID: randHex(10), Local: true, Host: "localhost", SSHPort: 22, SSHUser: "root", Status: "new",
			Name: localName(), WebUser: "firefox", Resolution: "1920x1080"}
	} else {
		fmt.Println(dim("  Already set up; press Enter to keep each value."))
	}
	if sv.Status != "installed" && (portBusy("80") || portBusy("443")) && !nginxActive() {
		fmt.Println("  " + cYel + "Port 80 or 443 is used by another program; the install will fail until it is free." + cReset)
	}
	fmt.Println(dim("  Point the domain's A record to this server's IP first."))
	for {
		d := strings.ToLower(strings.TrimSpace(prompt("Domain for Firefox (e.g. fire.example.com)", sv.Domain)))
		if domainRe.MatchString(d) {
			sv.Domain = d
			break
		}
		fmt.Println("  " + cRed + "Not a valid domain." + cReset)
	}
	for {
		u := strings.TrimSpace(prompt("Firefox login username", sv.WebUser))
		if userRe.MatchString(u) {
			sv.WebUser = u
			break
		}
		fmt.Println("  " + cRed + "3 to 32 letters, digits, dot, dash or underscore." + cReset)
	}
	for {
		q := "Firefox login password (min 8)"
		if sv.WebPass != "" {
			q += dim(" [Enter = keep]")
		}
		p := readSecret(q)
		if p == "" && sv.WebPass != "" {
			break
		}
		if len(p) < 8 {
			fmt.Println("  " + cRed + "At least 8 characters." + cReset)
			continue
		}
		if readSecret("Repeat password") != p {
			fmt.Println("  " + cRed + "Passwords do not match." + cReset)
			continue
		}
		sv.WebPass = st.Encrypt(p)
		break
	}
	for {
		r := strings.TrimSpace(prompt("Screen resolution", sv.Resolution))
		if resRe.MatchString(r) {
			sv.Resolution = r
			break
		}
		fmt.Println("  " + cRed + "Use WIDTHxHEIGHT, e.g. 1920x1080." + cReset)
	}
	sv.Name = orStr(sv.Name, localName())
	if err := st.SaveServer(sv); err != nil {
		fmt.Println("  Save failed:", err)
		return
	}
	fmt.Println()
	err := NewRunner(st).RunSync(sv.ID, "install", func(l string) { fmt.Println("  " + dim("│") + " " + l) })
	fmt.Println()
	if err != nil {
		fmt.Println("  " + cRed + "Firefox install failed." + cReset + " Fix the error above, then retry from the menu (sf, item 10) or the panel.")
		return
	}
	fmt.Println("  " + cGreen + "✔ Firefox is ready" + cReset)
	fmt.Println("    Open:      " + bold("https://"+sv.Domain))
	fmt.Println("    Username:  " + sv.WebUser)
	fmt.Println(dim("    Open ports 80 and 443 in your provider's firewall if it has one."))
	fmt.Println()
}

func nginxActive() bool { return svc("is-active", "nginx") == "active" }
