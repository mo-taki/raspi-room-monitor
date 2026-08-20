import json
import locale
import os
import tempfile
import time
from datetime import datetime

import mh_z19
import timeout_decorator

import drivers

LATEST_JSON_PATH = '/run/room-monitor/latest.json'
TEMP_OFFSET = -1
INTERVAL_SEC = 1

@timeout_decorator.timeout(10)
def read_sensor():
    value = None
    while not value:
        value = mh_z19.read_all()
    return value

def write_latest(co2, temp):
    payload = {'co2': co2, 'temperature': temp, 'timestamp': int(time.time())}
    fd, tmp_path = tempfile.mkstemp(dir=os.path.dirname(LATEST_JSON_PATH))
    try:
        with os.fdopen(fd, 'w') as f:
            json.dump(payload, f)
        os.chmod(tmp_path, 0o644)
        os.replace(tmp_path, LATEST_JSON_PATH)
    except BaseException:
        os.remove(tmp_path)
        raise

def update_display(display, co2, temp):
    now = datetime.now()
    display.lcd_display_string(now.strftime('%m/%d%a%H:%M:%S'), 1)
    display.lcd_display_string('CO2:{} TEMP:{}{}'.format(co2, temp, chr(0xDF)), 2)

def main():
    mh_z19.abc_off()

    locale.setlocale(locale.LC_TIME, 'C.UTF-8')
    display = drivers.Lcd()

    while True:
        sensor_info = read_sensor()
        co2 = sensor_info['co2']
        temp = sensor_info['temperature'] + TEMP_OFFSET

        update_display(display, co2, temp)
        write_latest(co2, temp)
        time.sleep(INTERVAL_SEC)

if __name__ == '__main__':
    main()
