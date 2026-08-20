# raspi-room-monitor

Raspberry Pi + MH-Z19 センサで部屋のCO2濃度・温度を測定し、LCD表示・Nagios監視・LINE通知を行う自宅監視システム。

![img](docs/ss.jpeg)

## 構成

```
☆[home-rasp (Raspberry Pi)]
  room_monitor.py (systemd常駐)
    ├─ MH-Z19 センサ読み取り
    ├─ LCD 表示
    └─ /run/room-monitor/latest.json に最新値を書き出し
  check_co2 / check_cpu_temp ← NRPE経由で実行。latest.json を読むだけ
        ↑
        ↑ NRPE (5666)
        ↑
☆[home-gmk (GMKtecミニPC, AlmaLinux 9)]
  Nagios Core (EPEL) ── conf.d/ の定義で home-rasp と home-gmk 自身を監視
    └─ 通知: alert_to_line → LINE Messaging API
```

## リポジトリ構成

| パス                                    | 内容                                                                  |
| --------------------------------------- | --------------------------------------------------------------------- |
| `cmd/check_co2`                         | Nagiosプラグイン: latest.json からCO2濃度を判定 (Go)                  |
| `cmd/check_cpu_temp`                    | Nagiosプラグイン: sysfs からCPU温度を判定 (Go)                        |
| `cmd/alert_to_line`                     | Nagios通知コマンド: LINE Messaging API へ送信 (Go)                    |
| `internal/nagios`                       | exit code 定数・閾値判定の共通処理                                    |
| `monitor/`                              | ラズパイ常駐デーモン (Python) + LCDドライバ                           |
| `systemd/room-monitor.service`          | ラズパイ用 unit(リポジトリのクローンパスを直接参照)                   |
| `nagios/conf.d/`                        | Nagiosホストの自作オブジェクト定義(実機 `/etc/nagios/conf.d/` の原本) |
| `nagios/nagios.service.d/override.conf` | LINE環境変数を注入する drop-in                                        |
| `nagios/nrpe.d/room-monitor.cfg`        | ラズパイ側 NRPE コマンド定義(閾値はここ)                              |
| `Makefile`                              | クロスコンパイルと各ホストへのデプロイ                                |

## セットアップ

### home-rasp (Raspberry Pi): 監視対象

```bash
git clone git@github.com:mo-taki/raspi-room-monitor.git ~/work/raspi-room-monitor
sudo pip3 install -r ~/work/raspi-room-monitor/monitor/requirements.txt

sudo cp ~/work/raspi-room-monitor/systemd/room-monitor.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now room-monitor
cat /run/room-monitor/latest.json

sudo apt install nagios-nrpe-server monitoring-plugins-basic
sudo cp ~/work/raspi-room-monitor/nagios/nrpe.d/room-monitor.cfg /etc/nagios/nrpe.d/
sudo vi /etc/nagios/nrpe.cfg
# allowed_hosts に home-gmk のIPを追加
sudo systemctl restart nagios-nrpe-server
```

バイナリは Mac から `make deploy-rasp` で配置(→ `/usr/local/bin/`)。

### home-gmk (AlmaLinux 9): 監視サーバー

```bash
sudo dnf install epel-release
sudo dnf install nagios nagios-plugins-all nagios-plugins-nrpe httpd

sudo mkdir /etc/nagios/conf.d
#   conf.d/*.cfg → /etc/nagios/conf.d/

sudo mkdir -p /etc/sysconfig/nagios
sudo vi /etc/sysconfig/nagios/line.env
#   line.env.example → /etc/sysconfig/nagios/line.env
sudo chmod 600 /etc/sysconfig/nagios/line.env
sudo mkdir -p /etc/systemd/system/nagios.service.d
#   nagios/nagios.service.d/override.conf → /etc/systemd/system/nagios.service.d/
sudo systemctl daemon-reload

sudo htpasswd -c /etc/nagios/passwd nagiosadmin
sudo firewall-cmd --add-service=http --permanent && sudo firewall-cmd --reload

sudo nagios -v /etc/nagios/nagios.cfg
sudo systemctl enable --now nagios httpd
```

バイナリは Mac から `make deploy-nagios` で配置(→ `/usr/lib64/nagios/plugins/`)。

## メモ

- センサーの仕様上、定期的にセンサーのキャリブレーションが必要（数ヶ月に1度）
  1. 30分程度外気に触れさせる
  2. `sudo systemctl stop room-monitor `
  3. `sudo python3 -m mh_z19 --zero_point_calibration`
  4. `sudo systemctl start room-monitor`

## TODO

- CO2, 気温グラフ化したい
