import base64
import os
import plistlib
import textwrap

BASE = r"C:\Users\Administrator\.gemini\antigravity\scratch\gift\apps"
icon_bytes = open(os.path.join(BASE, "assets", "icon-180.png"), "rb").read()

profile = {
    "PayloadContent": [
        {
            "FullScreen": True,
            "Icon": icon_bytes,
            "IgnoreManifestScope": True,
            "IsRemovable": True,
            "Label": "灵感续杯站",
            "PayloadDescription": "将「Hins 的灵感续杯站」添加到主屏幕，全屏独立运行",
            "PayloadDisplayName": "灵感续杯站",
            "PayloadIdentifier": "cn.junehins.gift.station.webclip",
            "PayloadType": "com.apple.webClip.managed",
            "PayloadUUID": "7E4B2D18-9F3C-4A86-B2E1-5D9C41A80F12",
            "PayloadVersion": 1,
            "Precomposed": True,
            "URL": "https://gift.junehins.cn/app",
        }
    ],
    "PayloadDescription": "安装后将在主屏幕生成「灵感续杯站」独立全屏图标，随时打开尼泊尔手工本电子伴侣。",
    "PayloadDisplayName": "Hins 的灵感续杯站",
    "PayloadIdentifier": "cn.junehins.gift.station.profile",
    "PayloadOrganization": "Hins",
    "PayloadRemovalDisallowed": False,
    "PayloadType": "Configuration",
    "PayloadUUID": "3A9C6E21-4D58-4F0B-8A17-C6E29B4D10A8",
    "PayloadVersion": 1,
}

out_path = os.path.join(BASE, "ios", "HinsStation-iOS.mobileconfig")
with open(out_path, "wb") as f:
    plistlib.dump(profile, f, fmt=plistlib.FMT_XML, sort_keys=True)

loaded = plistlib.loads(open(out_path, "rb").read())
print("MOBILECONFIG VALID:", loaded["PayloadDisplayName"], "total bytes:", os.path.getsize(out_path), "icon bytes:", len(loaded["PayloadContent"][0]["Icon"]))
