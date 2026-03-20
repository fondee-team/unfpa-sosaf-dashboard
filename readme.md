# 📊 Traffy Fondue Staff Dashboard
### (UNFPA SOSAF Dashboard Initiative)

โปรเจกต์สำหรับดึงข้อมูลสถิติการใช้งานระบบของเจ้าหน้าที่ (Staff/Admin) ในแต่ละหน่วยงานจากฐานข้อมูล Traffy Fondue (PostgreSQL) เพื่อนำมาประมวลผลและแสดงผลบน Dashboard ที่สวยงาม เข้าใจง่าย และทำงานได้อย่างรวดเร็วผ่าน GitHub Pages

---

## ✨ จุดเด่นของระบบ (Key Features)

*   **Serverless Dashboard:** หน้าเว็บเป็น Static HTML/JS 100% (Tailwind CSS + Chart.js) ไม่ต้องมี Backend Server รันตลอดเวลา ทำให้ประหยัดค่าใช้จ่ายและรองรับคนเข้าใช้งานจำนวนมากได้โดยที่เว็บไม่ล่ม
*   **Automated Workflow:** สคริปต์ Golang ทำหน้าที่เชื่อมต่อ Database, ประมวลผล Query, สร้างไฟล์ JSON และทำ CI/CD (Git Push) ให้อัตโนมัติในคำสั่งเดียว
*   **Historical Data:** ระบบจัดเก็บข้อมูลแยกตามรายวัน (Daily Snapshot) ทำให้สามารถเลือกดูข้อมูลย้อนหลังได้ผ่าน Date Selector บนหน้าเว็บ
*   **High Performance UI:**
    *   **Interactive Charts:** แสดงผลกราฟภาพรวมด้วย Chart.js
    *   **Advanced Table:** ตารางข้อมูลที่สามารถค้นหา (Search) และเรียงลำดับ (Sorting) ได้อย่างลื่นไหล
    *   **Mobile-Responsive:** ออกแบบมาให้ใช้งานได้ดีทั้งบนคอมพิวเตอร์และมือถือ
*   **Privacy by Design:** ดึงเฉพาะข้อมูลเชิงสถิติภาพรวม (Aggregate Data) เช่น จำนวนคน และวันเวลาที่เข้าใช้งานล่าสุด ไม่มีการดึงข้อมูลส่วนบุคคล (PII) ของผู้ใช้ออกมา

---

## 🏗️ โครงสร้างโปรเจกต์ (Project Structure)

```text
.
├── docs/                   # โฟลเดอร์สำหรับทำ GitHub Pages (Static Site)
│   ├── data/               # แหล่งเก็บไฟล์ JSON สถิติ
│   │   ├── index.json      # ไฟล์สารบัญรวบรวมวันที่ที่มีข้อมูล
│   │   └── YYYY-MM-DD.json # ข้อมูลสถิติรายวัน
│   └── index.html          # หน้าเว็บ Dashboard หลัก
├── main.go                 # สคริปต์ Golang หลัก (Data Fetcher & Generator)
├── config.json             # (⚠️ ห้าม Commit) ไฟล์ตั้งค่าฐานข้อมูลและรหัสจังหวัด
├── go.mod / go.sum         # ไฟล์จัดการ Dependencies ของ Go
└── .gitignore              # กำหนดไฟล์ที่ไม่ต้องนำขึ้น Git (เช่น config.json)
```

---

## 🛠️ วิธีการติดตั้งและตั้งค่า (Setup & Configuration)

### 1. สิ่งที่ต้องมี (Prerequisites)
*   **Go (Golang):** ติดตั้งเวอร์ชันล่าสุดในเครื่อง ([golang.org](https://golang.org/))
*   **Database Access:** สิทธิ์การเข้าถึงฐานข้อมูล PostgreSQL ของ Traffy Fondue
*   **Git:** สำหรับการ Push ข้อมูลขึ้น GitHub

### 2. การตั้งค่าไฟล์ `config.json`
สร้างไฟล์ `config.json` ไว้ที่ Root ของโปรเจกต์ (ไฟล์นี้จะถูก Ignore โดย Git เพื่อความปลอดภัย) และใส่ข้อมูลดังนี้:

```json
{
  "database": {
    "host": "your_db_host",
    "port": 5432,
    "user": "your_user",
    "password": "your_password",
    "dbname": "your_dbname",
    "sslmode": "require"
  },
  "excluded_users": [1, 2, 3], 
  "provinces": {
    "chiang_rai": [101, 102],
    "pattani": [201, 202],
    "bangkok": [301, 302, 303]
    // เพิ่มจังหวัดและ Array ของ Group ID ตามต้องการ
  }
}
```
*   `excluded_users`: รายชื่อ User ID ที่ไม่ต้องการนำมานับสถิติ (เช่น บัญชีทดสอบหรือ Admin ส่วนกลาง)
*   `provinces`: การจัดกลุ่มหน่วยงาน (Group ID) แยกตามจังหวัด

---

## 🚀 การใช้งาน (Usage)

### 1. การอัปเดตข้อมูล (Update Data)
ทุกครั้งที่ต้องการอัปเดตสถิติล่าสุด ให้รันคำสั่ง:
```bash
go run main.go
```
**สิ่งที่ระบบจะทำอัตโนมัติ:**
1.  เชื่อมต่อ Database และรัน SQL Query เพื่อดึงสถิติตามจังหวัดที่ตั้งค่าไว้
2.  สร้างไฟล์ JSON ใหม่ใน `docs/data/YYYY-MM-DD.json`
3.  อัปเดตไฟล์ `docs/data/index.json` เพื่อให้หน้าเว็บทราบว่ามีข้อมูลใหม่
4.  ทำการ `git add`, `git commit` และ `git push` ขึ้น GitHub ให้ทันที

### 2. การดูหน้า Dashboard (Local Preview)
หากต้องการทดสอบหน้าเว็บในเครื่อง **ห้ามดับเบิลคลิกเปิดไฟล์ `index.html` ตรงๆ** เพราะจะติดปัญหา CORS ในการดึงไฟล์ JSON ให้ใช้ HTTP Server แทน:
```bash
cd docs
python3 -m http.server 8000
```
จากนั้นเข้าชมที่ `http://localhost:8000`

---

## 🌐 การใช้งานบน GitHub Pages (Deployment)

1.  Push โปรเจกต์ขึ้น GitHub Repository ของคุณ
2.  ไปที่เมนู **Settings > Pages**
3.  ในหัวข้อ **Build and deployment**:
    *   Source: เลือก `Deploy from a branch`
    *   Branch: เลือก `main` (หรือ branch หลักของคุณ) และเลือกโฟลเดอร์ `/docs`
4.  กด **Save** และรอ 1-2 นาที คุณจะได้ URL สำหรับเข้าใช้งาน Dashboard

---

## 💡 ข้อมูลเพิ่มเติมสำหรับนักพัฒนา

*   **SQL Query:** ใน `main.go` ใช้ CTE (`WITH province_map`) เพื่อความเร็วในการ Map ข้อมูลขนาดใหญ่จากฐานข้อมูล
*   **UI Customization:** หน้าเว็บใช้ Tailwind CSS ผ่าน CDN หากต้องการแก้ไขสไตล์หรือเพิ่มกราฟ สามารถแก้ได้ที่ `docs/index.html`
*   **Sorting Logic:** ตารางในหน้าเว็บมีระบบจำค่าการเรียงลำดับ และจัดการกรณีข้อมูลว่าง (`-`) ให้ไปอยู่ท้ายสุดเสมอ

---
*Developed for UNFPA SOSAF Dashboard Initiative.*
