package app

const practiceLogReport = `set -e
sudo -u ubuntu mkdir -p /workspace/logs
sudo -u ubuntu tee /workspace/logs/daily.log >/dev/null <<'LOG'
08:00 INFO import started
08:01 ERROR sales.csv missing
08:02 INFO retry queued
08:05 ERROR stock.csv unreadable
08:10 INFO import finished
LOG
`

const practiceCollectFiles = `set -e
sudo -u ubuntu mkdir -p /workspace/incoming
sudo -u ubuntu tee /workspace/incoming/sales.txt >/dev/null <<'SALES'
status: ready
SALES
sudo -u ubuntu tee /workspace/incoming/stock.txt >/dev/null <<'STOCK'
status: ready
STOCK
sudo -u ubuntu tee /workspace/incoming/draft.txt >/dev/null <<'DRAFT'
status: review
DRAFT
sudo -u ubuntu tee /workspace/incoming/raw.csv >/dev/null <<'CSV'
item,quantity
paper,4
CSV
`

const practiceCSVCount = `set -e
sudo -u ubuntu tee /workspace/tickets.csv >/dev/null <<'CSV'
id,category
1,account
2,shipping
3,billing
4,shipping
5,account
6,shipping
CSV
`

const practiceHandoff = `set -e
sudo -u ubuntu mkdir -p /workspace/before /workspace/after
sudo -u ubuntu tee /workspace/before/service.conf >/dev/null <<'BEFORE'
title=Daily report
interval=15
format=csv
BEFORE
sudo -u ubuntu tee /workspace/after/service.conf >/dev/null <<'AFTER'
title=Daily report
interval=30
format=csv
AFTER
`
