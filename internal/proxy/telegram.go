package proxy

var telegramDCs = map[int]string{
	1: "149.154.175.55:443",
	2: "149.154.167.51:443",
	3: "149.154.175.100:443",
	4: "149.154.167.91:443",
	5: "91.108.56.130:443",
}

var telegramDCsPort80 = map[int]string{
	1: "149.154.175.55:80",
	2: "149.154.167.51:80",
	3: "149.154.175.100:80",
	4: "149.154.167.91:80",
	5: "91.108.56.130:80",
}

func getDCAddr(dcID int) string {
	if dcID < 1 || dcID > 5 {
		dcID = 1
	}
	return telegramDCs[dcID]
}

func getDCAddrPort80(dcID int) string {
	if dcID < 1 || dcID > 5 {
		dcID = 1
	}
	return telegramDCsPort80[dcID]
}
