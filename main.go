package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"time"

	"github.com/lib/pq"
)

// โครงสร้างอ่าน config.json
type Config struct {
	Database struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		User     string `json:"user"`
		Password string `json:"password"`
		DBName   string `json:"dbname"`
		SSLMode  string `json:"sslmode"`
	} `json:"database"`
	ExcludedUsers []int `json:"excluded_users"`
	Provinces     struct {
		ChiangRai   []int `json:"chiang_rai"`
		Pattani     []int `json:"pattani"`
		Yala        []int `json:"yala"`
		SingBuri    []int `json:"sing_buri"`
		SamutPrakan []int `json:"samut_prakan"`
		Songkhla    []int `json:"songkhla"`
		MaeHongSon  []int `json:"mae_hong_son"`
		Phrae       []int `json:"phrae"`
		RoiEt       []int `json:"roi_et"`
		UdonThani   []int `json:"udon_thani"`
		KhonKaen    []int `json:"khon_kaen"`
		Phuket      []int `json:"phuket"`
		Lamphun     []int `json:"lamphun"`
		Phayao      []int `json:"phayao"`
		Bangkok     []int `json:"bangkok"`
	} `json:"provinces"`
}

// โครงสร้างสำหรับแปลงเป็นไฟล์ JSON ให้หน้าเว็บนำไปแสดงผล
type StatJSON struct {
	GroupID         int    `json:"group_id"`
	Province        string `json:"province"`
	FonduegroupName string `json:"fonduegroup_name"`
	StaffCount      int    `json:"staff_count"`
	LastLogin       string `json:"last_login"`
}

func main() {
	log.Println("--- เริ่มการดึงข้อมูลและอัปเดต Dashboard ---")

	// 1. อ่านไฟล์ Config
	configFile, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatalf("❌ อ่านไฟล์ config.json ไม่ได้: %v", err)
	}

	var config Config
	if err := json.Unmarshal(configFile, &config); err != nil {
		log.Fatalf("❌ แปลงข้อมูล JSON ไม่สำเร็จ: %v", err)
	}

	// 2. เชื่อมต่อ Database
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Database.Host, config.Database.Port, config.Database.User,
		config.Database.Password, config.Database.DBName, config.Database.SSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("❌ เชื่อมต่อฐานข้อมูลไม่ได้: %v", err)
	}
	defer db.Close()

	// 3. Query ข้อมูล (ใช้ตัวแปรจาก config)
	query := `
	WITH province_map AS (
		SELECT unnest($1::int[]) AS group_id, 'เชียงราย' AS province UNION ALL
		SELECT unnest($2::int[]), 'ปัตตานี' UNION ALL
		SELECT unnest($3::int[]), 'ยะลา' UNION ALL
		SELECT unnest($4::int[]), 'สิงห์บุรี' UNION ALL
		SELECT unnest($5::int[]), 'สมุทรปราการ' UNION ALL
		SELECT unnest($6::int[]), 'สงขลา' UNION ALL
		SELECT unnest($7::int[]), 'แม่ฮ่องสอน' UNION ALL
		SELECT unnest($8::int[]), 'แพร่' UNION ALL
		SELECT unnest($9::int[]), 'ร้อยเอ็ด' UNION ALL
		SELECT unnest($10::int[]), 'อุดรธานี' UNION ALL
		SELECT unnest($11::int[]), 'ขอนแก่น' UNION ALL
		SELECT unnest($12::int[]), 'ภูเก็ต' UNION ALL
		SELECT unnest($13::int[]), 'ลำพูน' UNION ALL
		SELECT unnest($14::int[]), 'พะเยา' UNION ALL
		SELECT unnest($15::int[]), 'กรุงเทพมหานคร'
	)
	SELECT
		fg.id,
		pm.province,
		fg.name AS fonduegroup_name,
		COUNT(vfm.id) AS staff_count,
		MAX(tu.last_login) AS last_login
	FROM province_map pm
	JOIN public.voice_fonduegroup AS fg ON pm.group_id = fg.id
	LEFT JOIN public.voice_fonduegroupmember AS vfm
		ON fg.id = vfm.group_id
		AND vfm.role IN ('admin', 'staff')
		AND NOT (vfm.user_id = ANY($16::int[]))
	LEFT JOIN public.traffy_user AS tu ON vfm.user_id = tu.id
	WHERE fg.deleted_at IS NULL
	GROUP BY fg.id, pm.province, fg.name
	ORDER BY pm.province ASC, staff_count DESC;
	`

	log.Println("⏳ กำลังดึงข้อมูลจาก Database...")
	rows, err := db.Query(query,
		pq.Array(config.Provinces.ChiangRai), pq.Array(config.Provinces.Pattani), pq.Array(config.Provinces.Yala),
		pq.Array(config.Provinces.SingBuri), pq.Array(config.Provinces.SamutPrakan), pq.Array(config.Provinces.Songkhla),
		pq.Array(config.Provinces.MaeHongSon), pq.Array(config.Provinces.Phrae), pq.Array(config.Provinces.RoiEt),
		pq.Array(config.Provinces.UdonThani), pq.Array(config.Provinces.KhonKaen), pq.Array(config.Provinces.Phuket),
		pq.Array(config.Provinces.Lamphun), pq.Array(config.Provinces.Phayao), pq.Array(config.Provinces.Bangkok),
		pq.Array(config.ExcludedUsers),
	)
	if err != nil {
		log.Fatalf("❌ Query ผิดพลาด: %v", err)
	}
	defer rows.Close()

	var results []StatJSON
	for rows.Next() {
		var groupID, staffCount int
		var province, fonduegroupName string
		var lastLogin sql.NullTime

		if err := rows.Scan(&groupID, &province, &fonduegroupName, &staffCount, &lastLogin); err != nil {
			log.Println("⚠️ ข้ามแถวที่มีปัญหา Scan ข้อมูล:", err)
			continue
		}

		lastLoginStr := "-"
		if lastLogin.Valid {
			lastLoginStr = lastLogin.Time.Format("2006-01-02 15:04:05")
		}

		results = append(results, StatJSON{
			GroupID:         groupID,
			Province:        province,
			FonduegroupName: fonduegroupName,
			StaffCount:      staffCount,
			LastLogin:       lastLoginStr,
		})
	}
	log.Printf("✅ ดึงข้อมูลสำเร็จ! พบ %d หน่วยงาน\n", len(results))

	// 4. สร้างและบันทึกไฟล์ JSON ของวันนี้
	today := time.Now().Format("2006-01-02")
	fileName := fmt.Sprintf("%s.json", today)
	dataPath := filepath.Join("docs", "data", fileName)

	fileData, _ := json.MarshalIndent(results, "", "  ")
	if err := os.WriteFile(dataPath, fileData, 0644); err != nil {
		log.Fatalf("❌ บันทึกไฟล์ %s ไม่สำเร็จ: %v", dataPath, err)
	}
	log.Printf("📁 บันทึกข้อมูลลงไฟล์ %s เรียบร้อย\n", dataPath)

	// 5. อัปเดตไฟล์ index.json (สารบัญวันที่)
	updateIndexJSON(today)

	// 6. รันคำสั่ง Git Push ขึ้น GitHub อัตโนมัติ
	log.Println("🚀 กำลังอัปโหลดข้อมูลขึ้น GitHub...")
	runGitCommand("git", "add", "docs/data/")
	runGitCommand("git", "commit", "-m", fmt.Sprintf("Auto-update data for %s", today))
	// หากไม่มีอะไรให้ commit (ข้อมูลเหมือนเดิมเป๊ะ) git commit จะ error แต่เราข้ามได้

	err = runGitCommand("git", "push", "origin", "main") // เปลี่ยน main เป็น master ถ้า repo คุณใช้ master
	if err != nil {
		log.Println("⚠️ Push ไม่สำเร็จ (อาจจะยังไม่มีการเชื่อมต่อ Remote Repo หรือข้อมูลไม่มีการเปลี่ยนแปลง)")
	} else {
		log.Println("✅ อัปโหลดขึ้น GitHub Pages สำเร็จ!")
	}
	log.Println("--- เสร็จสิ้นกระบวนการ ---")
}

// ฟังก์ชันอัปเดตไฟล์ index.json เพื่อบันทึกว่ามีข้อมูลของวันไหนบ้าง
func updateIndexJSON(today string) {
	indexPath := filepath.Join("docs", "data", "index.json")
	var dates []string

	// อ่านไฟล์เดิมถ้ามี
	if data, err := os.ReadFile(indexPath); err == nil {
		json.Unmarshal(data, &dates)
	}

	// เช็คว่ามีของวันนี้หรือยัง ถ้ายังให้เพิ่มเข้าไป
	exists := false
	for _, d := range dates {
		if d == today {
			exists = true
			break
		}
	}

	if !exists {
		dates = append(dates, today)
		// เรียงลำดับจากใหม่ไปเก่า
		sort.Slice(dates, func(i, j int) bool {
			return dates[i] > dates[j]
		})

		indexData, _ := json.MarshalIndent(dates, "", "  ")
		os.WriteFile(indexPath, indexData, 0644)
	}
}

// ฟังก์ชันรันคำสั่ง Command Line สำหรับ Git
func runGitCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
