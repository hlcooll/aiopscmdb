# CMDB

This repository is initialized for CMDB-related work.




验证已通过：
cd services/api-go
go test ./...
go build ./cmd/api
Python 语法检查也通过：
python3 -m py_compile services/ai-python/app/main.py
我还实际启动了 Go API，验证了：
GET /healthz
GET /api/dashboard
POST /api/alerts/alert-db-cpu/diagnose



cd /Volumes/ssd/codex/cmdb
npm run dev

http://localhost:5173/


cd /Volumes/ssd/codex/cmdb/services/api-go
go run ./cmd/api

http://localhost:8080
curl http://localhost:8080/healthz
curl http://localhost:8080/api/dashboard

cd /Volumes/ssd/codex/cmdb/services/ai-python
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --host 0.0.0.0 --port 8090
