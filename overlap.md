# DNS Toolkit - Detailed Overlap Analysis

This document provides comprehensive overlap analysis between different DNS sources, showing how entries are shared across blocklists and allowlists.

**Last Updated:** 2026-12-12 11:46:00 UTC

## How to read this analysis

- Unique Entries (same list type): number of entries found only in this source when compared with other sources of the same list type (blocklist vs. blocklist, allowlist vs. allowlist). If this is `0` the source is fully covered by other sources of the same list type.
- Conflicts (cross-list overlaps): entries from this source that also appear in sources of a different list type (for example an entry present in a blocklist and an allowlist). Conflicts may indicate data mismatches.
- Overlap % (in the table): shown relative to the target source (overlap_count / target_total_count). High values mean the target is largely covered by this source.
- High overlap with low Unique: the source is mostly redundant and can be deprioritized or disabled.
- Low overlap with high Unique: the source contributes unique entries and may be valuable to keep.

## Overview

| Metric | Value |
|--------|-------|
| Total Sources Analyzed | 160 |
| Total Entries Analyzed | 9.3M |

**Sources by List Type:**

| List Type | Count |
|-----------|-------|
| blocklist | 138 |
| allowlist | 22 |

**Sources by Type:**

| Source Type | Count |
|-------------|-------|
| adguard | 32 |
| cidr_ipv4 | 3 |
| domain | 87 |
| ipv4 | 38 |

## Detailed Source Analysis

### 1Hosts (Lite)

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 203.0K | Targets: 68 | Unique: 0 | Conflicts: 51</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Adaway | blocklist | hostname | 6.5K | 4.9K | 74.6% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 241 | 68.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.4K | 67.7% |
| YousList | blocklist | hostname | 625 | 419 | 67.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 11.3K | 60.8% |
| WaLLy3K | blocklist | domain | 351 | 171 | 48.7% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 30.5K | 47.3% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 311 | 45.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 165 | 44.0% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 585 | 35.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 139 | 34.8% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 34 | 34.7% |
| hufilter | blocklist | hostname | 92 | 31 | 33.7% |
| hkamran80_smarttv | blocklist | domain | 294 | 96 | 32.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 109 | 29.9% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 8.0K | 25.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 3.7K | 24.3% |
| quidsup_notrack-malware | blocklist | domain | 125 | 29 | 23.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 49.9K | 21.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.6K | 20.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 37.3K | 18.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 37.2K | 17.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 2.5K | 16.7% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 10.8K | 14.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 13.2K | 13.6% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.6K | 13.3% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 4.4K | 11.9% |
| tranco | allowlist | domain_top | 500 | 33 | 6.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 3.9K | 3.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 142 | 2.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 16 | 2.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 77 | 2.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 77 | 2.0% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 20 | 1.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 211 | 1.3% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 3.3K | 1.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 563 | 0.9% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 669 | 0.9% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 26 | 0.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 3 | 0.7% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 18 | 0.7% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 67 | 0.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 131 | 0.5% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 457 | 0.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 42 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 21 | 0.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 11 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 723 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 33 | 0.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 459 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 16 | 0.2% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 1 | 0.2% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 5 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 211 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 630 | 0.1% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 427 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.2K | 0.1% |
| kadantiscam | blocklist | domain | 61.9K | 84 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 39 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 3 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 73 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 121 | 0.0% |

</details>

---

### abpvn_hosts

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.0K | Targets: 8 | Unique: 947 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 28 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 22 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.2K | 2 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 21 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 1 | 0.0% |

</details>

---

### Adaway

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.5K | Targets: 48 | Unique: 0 | Conflicts: 35</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| YousList | blocklist | hostname | 625 | 111 | 17.8% |
| WaLLy3K | blocklist | domain | 351 | 54 | 15.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2.7K | 14.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 6.4K | 8.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 268 | 7.5% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 6.5K | 6.7% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 6 | 6.1% |
| hufilter | blocklist | hostname | 92 | 5 | 5.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 17 | 4.5% |
| tranco | allowlist | domain_top | 500 | 19 | 3.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 404 | 3.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 433 | 2.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 10 | 2.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.9K | 2.4% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 10 | 1.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 11 | 1.5% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 520 | 1.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 409 | 1.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 4 | 1.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 696 | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 2.1K | 1.0% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 3 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 25 | 0.7% |
| HaGeZi Pro | blocklist | domain | 235.0K | 1.6K | 0.7% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 25 | 0.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 92 | 0.6% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1.0K | 0.5% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 5 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 14 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 16 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 28 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 26 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 33 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 50 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 14 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |

</details>

---

### AdBlockID

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 92 | Targets: 8 | Unique: 33 | Conflicts: 58</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | allowlist | adguard | 216 | 1 | 0.5% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 3 | 0.2% |
| Easy Privacy | blocklist | adguard | 56.2K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 4 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 35 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 5 | 0.0% |

</details>

---

### AdGuard Base filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.3K | Targets: 15 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 64.4K | 522 | 0.8% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 673 | 0.3% |
| EasyList | blocklist | adguard | 68.7K | 122 | 0.2% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 522 | 0.2% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.2K | 44 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 36 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 3 | 0.1% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 9 | 0.1% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 1 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 8 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 47 | 0.0% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.5K | 1 | 0.0% |

</details>

---

### AdGuard Base filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 678 | Targets: 28 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 522 | 0.8% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 155 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 13 | 0.4% |
| YousList | blocklist | hostname | 625 | 2 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 654 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 58 | 0.3% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 311 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 10 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 522 | 0.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 537 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 12 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 40 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 36 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 7 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 47 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 33 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 2 | 0.0% |

</details>

---

### AdGuard CNAME Mail Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 394.5K | Targets: 14 | Unique: 394.1K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| 1Hosts (Lite) | blocklist | domain | 203.0K | 427 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 4 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 3 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 9 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 4 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 2 | 0.0% |

</details>

---

### AdGuard CNAME Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 296.9K | Targets: 22 | Unique: 173.3K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 106.7K | 52.7% |
| hufilter | blocklist | hostname | 92 | 16 | 17.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 2.3K | 15.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 585 | 3.8% |
| HaGeZi Pro | blocklist | domain | 235.0K | 6.8K | 2.9% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1.0K | 1.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.3K | 1.6% |
| Adaway | blocklist | hostname | 6.5K | 50 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 30 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 809 | 0.8% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 206 | 0.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 1.2K | 0.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 75 | 0.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 360 | 0.5% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 2 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 43 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 60 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 3 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |

</details>

---

### AdGuard DNS filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 202.5K | Targets: 67 | Unique: 0 | Conflicts: 39</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | domain_adguard | 678 | 654 | 96.5% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.5K | 93.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 58.1K | 90.2% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 296 | 84.1% |
| hufilter | blocklist | hostname | 92 | 70 | 76.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1.6K | 45.3% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 106.7K | 36.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 80.9K | 34.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 63.2K | 29.6% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5.0K | 26.9% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 8.0K | 25.2% |
| YousList | blocklist | hostname | 625 | 152 | 24.3% |
| quidsup_notrack-malware | blocklist | domain | 125 | 28 | 22.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 37.3K | 18.4% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 17 | 17.3% |
| Adaway | blocklist | hostname | 6.5K | 1.0K | 15.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2.1K | 13.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.2K | 11.9% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 1.8K | 11.8% |
| WaLLy3K | blocklist | domain | 351 | 36 | 10.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 24 | 6.6% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 2.4K | 6.5% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 21 | 5.6% |
| tranco | allowlist | domain_top | 500 | 27 | 5.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 5.0K | 5.1% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 20 | 5.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 552 | 4.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.2K | 4.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 4.4K | 3.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 10 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 35 | 0.9% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 35 | 0.9% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 10 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 113 | 0.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 274 | 0.4% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 45 | 0.4% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 342 | 0.4% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 183 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 11 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 10 | 0.2% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 261 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 10 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 2 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 7 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 202 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 3 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 103 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 8 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 340 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 12 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 6 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 29 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 29 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 533 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |

</details>

---

### AdGuard DNS filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 203.3K | Targets: 26 | Unique: 0 | Conflicts: 205</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardSDNSFilter_exceptions | allowlist | adguard | 208 | 204 | 98.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 92.5% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 58.1K | 90.2% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 1.2K | 87.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 74.1% |
| EasyList | blocklist | adguard | 68.7K | 49.0K | 71.4% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 673 | 51.9% |
| Easy Privacy | blocklist | adguard | 56.2K | 28.9K | 51.4% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 63.2K | 29.6% |
| local_adg_blocklist | blocklist | adguard | 7 | 2 | 28.6% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 53 | 14.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 2.4K | 6.5% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 4.4K | 3.4% |
| abpvn_hosts | blocklist | adguard | 1.0K | 22 | 2.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 30 | 2.0% |
| AdBlockID | allowlist | adguard | 92 | 1 | 1.1% |
| AdBlockID | blocklist | adguard | 3.8K | 35 | 0.9% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 10 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 113 | 0.7% |
| CJX Annoyance | blocklist | adguard | 1.8K | 9 | 0.5% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 39 | 0.5% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 10 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 2 | 0.1% |
| RPiList_specials-phishing | blocklist | adguard | 150.4K | 12 | 0.0% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.5K | 1 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 226 | 0.0% |

</details>

---

### AdGuard Spyware Filter - Mobile

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.3K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 5 | 1.4% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 803 | 1.2% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 1.2K | 0.6% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 799 | 0.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 72 | 0.2% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.2K | 78 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 4 | 0.0% |

</details>

---

### AdGuardSDNSFilter_exceptions

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 208 | Targets: 1 | Unique: 4 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | allowlist | adguard | 216 | 204 | 94.4% |

</details>

---

### AdGuardTeam_HttpsExclusions_android

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 97 | Targets: 10 | Unique: 71 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 5 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 5 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_banks

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 4.0K | Targets: 9 | Unique: 4.0K | Conflicts: 22</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 3 | 1.6% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 9 | 0.5% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 10 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_firefox

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 18 | Targets: 4 | Unique: 13 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_issues

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 67 | Targets: 6 | Unique: 58 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 2 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_mac

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 11 | Targets: 2 | Unique: 5 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |

</details>

---

### AdGuardTeam_HttpsExclusions_sensitive

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 182 | Targets: 12 | Unique: 155 | Conflicts: 15</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 3 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 11 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_windows

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 9 | Targets: 3 | Unique: 6 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |

</details>

---

### AntiAdBlockFilters

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 2.8K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 91.6% |
| Easy Privacy | blocklist | adguard | 56.2K | 2.0K | 3.6% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 2.0K | 1.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 2.0K | 0.9% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 25 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 59 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 1 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 1 | 0.0% |

</details>

---

### bigdargon_hostsVN

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 18.6K | Targets: 55 | Unique: 0 | Conflicts: 50</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.0K | 56.2% |
| Adaway | blocklist | hostname | 6.5K | 2.7K | 41.5% |
| YousList | blocklist | hostname | 625 | 198 | 31.7% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 90 | 24.0% |
| WaLLy3K | blocklist | domain | 351 | 83 | 23.6% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 76 | 21.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 205 | 12.6% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 12 | 12.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 13 | 10.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 30 | 10.2% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 58 | 8.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 6.2K | 8.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1.1K | 8.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 7.6K | 7.9% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.2K | 7.8% |
| tranco | allowlist | domain_top | 500 | 36 | 7.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 4.6K | 7.2% |
| hufilter | blocklist | hostname | 92 | 6 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 2.0K | 6.4% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 21 | 5.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 11.3K | 5.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 21 | 5.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1.5K | 4.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 6.9K | 2.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 6.3K | 2.9% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 5.0K | 2.5% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 524 | 1.9% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 14 | 1.9% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 42 | 1.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 42 | 1.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 57 | 0.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 540 | 0.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 141 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 157 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 1 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 4 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 18 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 8 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 52 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 9 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 25 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 8 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 142 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 5 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 43 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 10 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 27 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 14 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 98 | 0.0% |

</details>

---

### BinaryDefense_Banlist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 993 | Targets: 20 | Unique: 0 | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 274 | 18 | 6.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 198 | 2.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 94 | 1.8% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 266 | 1.8% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 189 | 1.4% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 27 | 1.4% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 506 | 1.4% |
| Greensnow | blocklist | ipv4 | 2.4K | 29 | 1.2% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 254 | 1.2% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 146 | 0.8% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 398 | 0.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 12 | 0.7% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 13 | 0.7% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 107 | 0.7% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 104 | 0.6% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 9 | 0.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 7 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 7 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 4 | 0.0% |

</details>

---

### BlockListDE_Brute

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.2K | Targets: 17 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1.1K | 6.1% |
| Greensnow | blocklist | ipv4 | 2.4K | 69 | 2.9% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 398 | 2.8% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 12 | 1.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 156 | 0.9% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 1 | 0.8% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 41 | 0.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 4 | 0.4% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 62 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 125 | 0.2% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 7 | 0.1% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 1 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 3 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 15 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 8 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |

</details>

---

### BlockListDE_Strong

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 274 | Targets: 18 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 97 | 5.5% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 92 | 5.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 94 | 5.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 59 | 2.3% |
| Greensnow | blocklist | ipv4 | 2.4K | 50 | 2.1% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 18 | 1.8% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 218 | 1.2% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 93 | 0.7% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 208 | 0.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 46 | 0.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 250 | 0.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 16 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 17 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 11 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 7 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |

</details>

---

### Blocklists UT1 Cryptojacking

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 11.5K | Targets: 37 | Unique: 10.0K | Conflicts: 5</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 3 | 2.4% |
| WaLLy3K | blocklist | domain | 351 | 4 | 1.1% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 24 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 265 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 21 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 33 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 74 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 196 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 4 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 188 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 45 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 17 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 8 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 4 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 35 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 2 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 264 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 67 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 49 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 4 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 40 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 128 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 34 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 4 | 0.0% |

</details>

---

### Blocklists UT1 Malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 240.0K | Targets: 48 | Unique: 4.1K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17.6K | 97.2% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 230 | 48.3% |
| phishing_army | blocklist | domain | 150.9K | 71.4K | 47.4% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 2.1K | 42.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 38.0K | 29.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 46.5K | 21.8% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 992 | 7.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 7 | 5.6% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 3.2K | 3.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 10.8K | 2.3% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 573 | 2.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 5.0K | 2.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 236 | 1.5% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 19.5K | 1.5% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 16.8K | 1.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1.3K | 1.3% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 281 | 0.8% |
| WaLLy3K | blocklist | domain | 351 | 2 | 0.6% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 114 | 0.4% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 49 | 0.4% |
| kadantiscam | blocklist | domain | 61.9K | 175 | 0.3% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 15 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 3 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 12 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 11 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 41 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 25 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 1 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 211 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 103 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 33 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 14 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 24 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 6 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 4 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 5 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 14 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 289 | 0.0% |

</details>

---

### Blocklists UT1 Shortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 4.6K | Targets: 32 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 4.1K | 68.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 175 | 35.1% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 61 | 14.6% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 5 | 0.7% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 8 | 0.5% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 67 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 23 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 98 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 15 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 26 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 90 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 26 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 5 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 76 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 11 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 18 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 7 | 0.0% |

</details>

---

### Borestad_AbuseIPDB_S100_3d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 57.7K | Targets: 32 | Unique: 2.9K | Conflicts: 42</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 274 | 250 | 91.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 3.2K | 62.8% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 712 | 60.2% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 769 | 43.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 768 | 42.6% |
| Greensnow | blocklist | ipv4 | 2.4K | 993 | 41.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 4.0K | 40.8% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 6.1K | 40.8% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 398 | 40.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 680 | 36.4% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 7.1K | 34.4% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 4.6K | 33.7% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 5.2K | 29.4% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 10.4K | 29.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 3.8K | 26.7% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 4.5K | 25.6% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 4 | 20.0% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 117 | 12.3% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 14 | 11.0% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 125 | 10.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 139 | 5.4% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 17 | 5.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4_cidr_expand | 80 | 4 | 5.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 433 | 2.5% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 11 | 2.2% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 42 | 1.7% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 42 | 0.4% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 42 | 0.4% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 368 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 7 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 2 | 0.0% |

</details>

---

### Boutetnico_URL_Shorteners

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 418 | Targets: 23 | Unique: 206 | Conflicts: 23</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Korlabs_UrlShortener | blocklist | domain | 499 | 65 | 13.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 61 | 1.3% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 6 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 11 | 0.7% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 16 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 13 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 4 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 10 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 1 | 0.0% |

</details>

---

### BruteforceBlocker

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.8K | Targets: 20 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 1.7K | 95.1% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 97 | 35.4% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 248 | 13.3% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 1.7K | 12.7% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1.2K | 6.6% |
| Greensnow | blocklist | ipv4 | 2.4K | 118 | 4.9% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 1.4K | 4.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 56 | 2.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 242 | 1.7% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 13 | 1.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 769 | 1.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 62 | 0.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 31 | 0.3% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 16 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 13 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 29 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 7 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 1 | 0.0% |

</details>

---

### CF_Torrent_Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 118 | Targets: 6 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 85 | 100.0% |
| Torrent Trackers | blocklist | domain | 519 | 109 | 21.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |

</details>

---

### CINSScore_BadGuys_Army

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 15.0K | Targets: 22 | Unique: 0 | Conflicts: 21</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 13.7K | 9.3K | 67.9% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 4.6K | 32.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 266 | 26.8% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 3.8K | 18.5% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 684 | 13.4% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 4.7K | 13.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 1.2K | 12.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 6.1K | 10.6% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 1.3K | 7.6% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 62 | 3.5% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 62 | 3.4% |
| Greensnow | blocklist | ipv4 | 2.4K | 81 | 3.3% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 262 | 1.5% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 27 | 1.4% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 1 | 0.4% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 5 | 0.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 47 | 0.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 21 | 0.2% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 21 | 0.2% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 29 | 0.0% |

</details>

---

### CJX Annoyance

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.8K | Targets: 7 | Unique: 1.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 53 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 9 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.2K | 4 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 1 | 0.0% |

</details>

---

### cyberhost_malware-blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 104.0K | Targets: 47 | Unique: 49.9K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 1.6K | 5.9% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 55 | 3 | 5.5% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 23 | 4.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 5 | 4.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 23.6K | 1.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 2.3K | 1.8% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 77 | 1.6% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 16.6K | 1.4% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 476 | 1.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 168 | 1.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3.2K | 1.3% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 137 | 0.9% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 2 | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 1.6K | 0.8% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 134 | 0.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 164 | 0.6% |
| phishing_army | blocklist | domain | 150.9K | 870 | 0.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| HaGeZi Pro | blocklist | domain | 235.0K | 825 | 0.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 168 | 0.3% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 252 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 35 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 6 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 18 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 457 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 627 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 17 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 42 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 1 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 183 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 27 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 13 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 5 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 5 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 19 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 15 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 11 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 294 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 70 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 2 | 0.0% |

</details>

---

### Dan Pollock's List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 13.1K | Targets: 54 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| YousList | blocklist | hostname | 625 | 108 | 17.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 13.0K | 13.4% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 48 | 12.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 425 | 11.9% |
| Adaway | blocklist | hostname | 6.5K | 404 | 6.2% |
| WaLLy3K | blocklist | domain | 351 | 20 | 5.7% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.1K | 5.7% |
| hufilter | blocklist | hostname | 92 | 5 | 5.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 19 | 5.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.6K | 4.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| hkamran80_smarttv | blocklist | domain | 294 | 9 | 3.1% |
| tranco | allowlist | domain_top | 500 | 10 | 2.0% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 9 | 1.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.6K | 1.3% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 9 | 1.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 189 | 1.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 2.4K | 1.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 365 | 1.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 553 | 0.9% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 279 | 0.8% |
| HaGeZi Pro | blocklist | domain | 235.0K | 1.6K | 0.7% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 992 | 0.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 552 | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 355 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 24 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 67 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 168 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 133 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 122 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 20 | 0.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 14 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 50 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 635 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 1 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 2 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 691 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 9 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 4 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 34 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 75 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 14 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 7 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 3 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 25 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 15 | 0.0% |

</details>

---

### DandelionSprout-Anti-Malware-List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 14.0K | Targets: 7 | Unique: 14.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | adguard | 1.3K | 9 | 0.7% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 4 | 0.5% |
| HaGeZi Most Abused TLDs | blocklist | adguard | 446 | 2 | 0.4% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 1 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 7 | 0.0% |

</details>

---

### DandelionSprout_AdGuardHome_Whitelist

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 285 | Targets: 1 | Unique: 40 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| TogoFire_AD_Settings_whitelist | allowlist | adguard | 1.8K | 245 | 13.9% |

</details>

---

### DanMeUK_TorExitNodes

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.2K | Targets: 16 | Unique: 216 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 5 | 25.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 10 | 7.9% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 712 | 1.2% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 12 | 1.0% |
| Greensnow | blocklist | ipv4 | 2.4K | 11 | 0.5% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 4 | 0.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 47 | 0.3% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 103 | 0.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 8 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 13 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 22 | 0.1% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 16 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 1 | 0.0% |

</details>

---

### Dogino_Discord_Official

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 43 | Targets: 4 | Unique: 8 | Conflicts: 14</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 7 | 1.4% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 14 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 7 | 0.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 7 | 0.2% |

</details>

---

### DoH_IP_blocklists

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.7K | Targets: 9 | Unique: 24 | Conflicts: 33</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 1.4K | 96.2% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 25 | 37.9% |
| DoH_IP_list | blocklist | ipv4 | 731 | 80 | 10.9% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 86 | 1.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 33 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 33 | 0.3% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 14 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 3 | 0.0% |

</details>

---

### DoH_IP_blocklists

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.2K | Targets: 9 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 1.1K | 29.9% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 858 | 5.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 5 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 1 | 0.0% |

</details>

---

### DoH_IP_list

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 731 | Targets: 7 | Unique: 0 | Conflicts: 22</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 26 | 39.4% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 558 | 8.1% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 78 | 5.3% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 80 | 4.7% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 22 | 0.2% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 22 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 2 | 0.0% |

</details>

---

### DoH_VPN_Proxy_Bypass

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 16.3K | Targets: 10 | Unique: 13.2K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 2.9K | 80.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 57 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 91 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 37 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 10 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.2K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 14 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 3 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 2 | 0.0% |

</details>

---

### DoH_VPN_Proxy_Bypass

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 16.3K | Targets: 38 | Unique: 11.5K | Conflicts: 12</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 2.9K | 80.0% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 858 | 72.3% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 1 | 5.6% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 57 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 91 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 14 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 176 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 6 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 13 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 11 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 9 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 20 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 4 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 539 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 42 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 37 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 5 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 18 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 10 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 5 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |

</details>

---

### DShield

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.1K | Targets: 18 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 5.1K | 29.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 5.1K | 24.7% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 94 | 9.5% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 2.8K | 8.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 722 | 7.4% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 3.2K | 5.6% |
| Greensnow | blocklist | ipv4 | 2.4K | 132 | 5.5% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 684 | 4.6% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 473 | 3.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 40 | 2.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 7 | 0.4% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 7 | 0.4% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 1 | 0.4% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 3 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 30 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 1 | 0.1% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |

</details>

---

### Easy Privacy

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 56.2K | Targets: 19 | Unique: 14.3K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | allowlist | adguard | 1 | 1 | 100.0% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 92.2% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 74.2% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 164 | 44.6% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 28.9K | 14.2% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 78 | 5.9% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 2.5K | 3.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 44 | 3.4% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 6.2K | 2.9% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 344 | 0.9% |
| CJX Annoyance | blocklist | adguard | 1.8K | 4 | 0.2% |
| abpvn_hosts | blocklist | adguard | 1.0K | 2 | 0.2% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 3 | 0.2% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 10 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 34 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 11 | 0.0% |
| AdBlockID | blocklist | adguard | 3.8K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 3 | 0.0% |

</details>

---

### EasyList

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 68.7K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 64.4K | 37.6K | 58.4% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 49.0K | 24.1% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 37.7K | 17.6% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 122 | 9.4% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 49 | 3.3% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 3.4K | 2.7% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 667 | 1.8% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 2 | 0.5% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 67 | 0.4% |
| AdBlockID | blocklist | adguard | 3.8K | 5 | 0.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 11 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 2 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| RedDragonWebDesign_block-everything | blocklist | adguard | 681 | 1 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 3 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 43 | 0.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 150.4K | 2 | 0.0% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 1 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.2K | 11 | 0.0% |

</details>

---

### EmergingThreats_CompromisedIPs

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.8K | Targets: 20 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 1.7K | 96.3% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 92 | 33.6% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 234 | 12.5% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 1.7K | 12.4% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1.1K | 6.3% |
| Greensnow | blocklist | ipv4 | 2.4K | 114 | 4.7% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 1.4K | 4.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 55 | 2.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 228 | 1.6% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 768 | 1.3% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 12 | 1.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 62 | 0.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 31 | 0.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 13 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 7 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 27 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 15 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 2 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 1 | 0.0% |

</details>

---

### ET_fwip

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5 | Targets: 1 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 5 | 0.0% |

</details>

---

### ET_fwip

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 1.8K | Targets: 2 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| spamhaus_drop | blocklist | cidr_ipv4 | 1.8K | 1.8K | 100.0% |
| Firehol_level1 | blocklist | cidr_ipv4 | 4.6K | 1.6K | 34.5% |

</details>

---

### fabriziosalmi_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 1.7K | Targets: 40 | Unique: 1.2K | Conflicts: 208</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| Dogino_Discord_Official | allowlist | domain | 43 | 14 | 32.6% |
| local_source_domain_allowlist | allowlist | domain | 42 | 13 | 31.0% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 2 | 28.6% |
| AdGuardTeam_HttpsExclusions_mac | allowlist | domain | 11 | 3 | 27.3% |
| tranco | allowlist | domain_top | 500 | 123 | 24.6% |
| AdGuardTeam_HttpsExclusions_windows | allowlist | domain | 9 | 1 | 11.1% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 2 | 11.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 56 | 7.8% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 11 | 2.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 10 | 2.0% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 3 | 1.6% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 3 | 0.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 9 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 8 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 6 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 42 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 4 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 5 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 11 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |

</details>

---

### FabrizioSalmi_DNS

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 66 | Targets: 7 | Unique: 0 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_list | blocklist | ipv4 | 731 | 26 | 3.6% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 25 | 1.7% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 25 | 1.5% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 34 | 0.5% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 16 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 16 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 4 | 0.0% |

</details>

---

### FakeWebshopListHUN

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 8.2K | Targets: 18 | Unique: 4.8K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hufilter | blocklist | hostname | 92 | 8 | 8.7% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3.2K | 0.7% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 25 | 0.4% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| kadantiscam | blocklist | domain | 61.9K | 14 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 20 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 14 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 7 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 21 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 24 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 15 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 22 | 0.0% |

</details>

---

### Firehol_Botscout_1d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 127 | Targets: 12 | Unique: 70 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 10 | 0.8% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 2 | 0.2% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 1 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 13 | 0.1% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 4 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 2 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 1 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 14 | 0.0% |
| Greensnow | blocklist | ipv4 | 2.4K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 7 | 0.0% |

</details>

---

### Firehol_CleanTalk

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 494 | Targets: 9 | Unique: 470 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 1 | 0.8% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 2 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 3 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 2 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 11 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |

</details>

---

### Firehol_CleanTalk_Top20

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 20 | Targets: 8 | Unique: 5 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 5 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 1 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 1 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 4 | 0.0% |

</details>

---

### Firehol_GPF_Comics

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 954 | Targets: 20 | Unique: 582 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 2 | 1.6% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 33 | 1.3% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 2 | 0.6% |
| Greensnow | blocklist | ipv4 | 2.4K | 11 | 0.5% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 4 | 0.3% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 4 | 0.3% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 41 | 0.2% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 15 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 117 | 0.2% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 61 | 0.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 1 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 12 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 25 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 20 | 0.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 2 | 0.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 8 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 11 | 0.0% |

</details>

---

### Firehol_level1

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 4.6K | Targets: 2 | Unique: 1.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | cidr_ipv4 | 1.8K | 1.6K | 89.8% |
| spamhaus_drop | blocklist | cidr_ipv4 | 1.8K | 1.6K | 89.7% |

</details>

---

### Firehol_level2

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 17.5K | Targets: 29 | Unique: 0 | Conflicts: 752</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DShield | blocklist | ipv4_range_expand | 5.1K | 5.1K | 100.0% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 1.1K | 85.4% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 218 | 79.6% |
| Greensnow | blocklist | ipv4 | 2.4K | 1.9K | 77.8% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 1.2K | 64.8% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 1.1K | 61.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 1.1K | 57.5% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 7.0K | 48.8% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 8.2K | 39.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 2.1K | 21.1% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 5.3K | 15.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 146 | 14.7% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 13 | 10.2% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 1.4K | 10.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 5.2K | 9.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1.3K | 8.9% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 752 | 6.5% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 752 | 6.5% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 41 | 4.3% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 75 | 2.9% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 22 | 1.9% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 20 | 0.8% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 3 | 0.6% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 69 | 0.4% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 1 | 0.3% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 63 | 0.0% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 1 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 2 | 0.0% |

</details>

---

### Firehol_level3

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 13.7K | Targets: 26 | Unique: 0 | Conflicts: 56</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 46 | 100.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 5.1K | 100.0% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 1.7K | 97.4% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 1.7K | 93.8% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 9.3K | 61.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 8.2K | 46.8% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 93 | 33.9% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 4.0K | 27.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 254 | 25.6% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 6.0K | 16.9% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 1.6K | 16.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 261 | 14.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 7.1K | 12.4% |
| Greensnow | blocklist | ipv4 | 2.4K | 228 | 9.4% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1.4K | 7.9% |
| local_source_ipv4_allowlist | allowlist | ipv4 | 62 | 3 | 4.8% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 25 | 2.6% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 54 | 2.1% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 15 | 1.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 107 | 0.6% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 53 | 0.5% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 53 | 0.5% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 4 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 120 | 0.1% |

</details>

---

### Firehol_SocksProxy_7d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 80 | Targets: 13 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 72 | 21.5% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 33 | 3.5% |
| Greensnow | blocklist | ipv4 | 2.4K | 18 | 0.7% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 42 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 20 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 5 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 5 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 6 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 1 | 0.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 1 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 29 | 0.0% |

</details>

---

### Firehol_SSLProxies_1d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 335 | Targets: 7 | Unique: 233 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 72 | 2.9% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 2 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 6 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 17 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1 | 0.0% |

</details>

---

### Frogeye-firstparty-trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.2K | Targets: 18 | Unique: 6.2K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 318 | 2.1% |
| Adaway | blocklist | hostname | 6.5K | 92 | 1.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.5K | 1.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1.8K | 0.9% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 2.3K | 0.8% |
| YousList | blocklist | hostname | 625 | 5 | 0.8% |
| WaLLy3K | blocklist | domain | 351 | 2 | 0.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 20 | 0.6% |
| HaGeZi Pro | blocklist | domain | 235.0K | 1.1K | 0.5% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 353 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 57 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 137 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 57 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 14 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 23 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 13 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 106 | 0.0% |

</details>

---

### GetAdmiral Domains Filter List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.6K | Targets: 18 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-annoyance | blocklist | domain | 352 | 290 | 82.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 393 | 11.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 488 | 1.5% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 205 | 1.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1.5K | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 1.6K | 0.8% |
| HaGeZi Pro | blocklist | domain | 235.0K | 1.6K | 0.7% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 399 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 585 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 186 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 26 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 66 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |

</details>

---

### GetAdmiral Domains Filter List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.6K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1.5K | 54.7% |
| Easy Privacy | blocklist | adguard | 56.2K | 1.5K | 2.7% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 1.6K | 0.8% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 1.5K | 0.7% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 26 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 66 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 1 | 0.0% |

</details>

---

### GlobalAntiScamOrg-blocklist-domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 11.2K | Targets: 18 | Unique: 7.5K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3.6K | 0.8% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 13 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 13 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 4 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 2 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |

</details>

---

### Greensnow

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.4K | Targets: 25 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 274 | 50 | 18.2% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1.9K | 10.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 187 | 10.0% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 118 | 6.6% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 114 | 6.3% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 69 | 5.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 466 | 4.8% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 29 | 2.9% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 132 | 2.6% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 853 | 2.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 274 | 1.9% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 296 | 1.7% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 993 | 1.7% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 11 | 1.2% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 153 | 1.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 228 | 1.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 11 | 0.9% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 1 | 0.8% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 18 | 0.7% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 81 | 0.5% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 7 | 0.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 16 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 13 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 1 | 0.0% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 1 | 0.0% |

</details>

---

### HaGeZi Amazon Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 375 | Targets: 18 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 4 | 1.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 90 | 0.5% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 17 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 26 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 19 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 60 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 165 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 315 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 21 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 46 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 36 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 11 | 0.0% |

</details>

---

### HaGeZi Apple Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 98 | Targets: 13 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 12 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 8 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 6 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 17 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 9 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 59 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 17 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 7 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 20 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 7 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 34 | 0.0% |

</details>

---

### HaGeZi DNS TIF Mini

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 128.5K | Targets: 59 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 386 | 81.1% |
| phishing_army | blocklist | domain | 150.9K | 57.8K | 38.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 74.9K | 35.0% |
| kadantiscam | blocklist | domain | 61.9K | 16.1K | 26.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6.7K | 24.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 26 | 20.8% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 2.7K | 16.8% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 38.0K | 15.9% |
| HaGeZi Pro | blocklist | domain | 235.0K | 35.5K | 15.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 14.2K | 14.7% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 46 | 9.2% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 47 | 6.9% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 4.0K | 6.2% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1.1K | 6.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 193 | 3.9% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1.1K | 3.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 540 | 2.9% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 355 | 2.7% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 144 | 2.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 265 | 2.3% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 6 | 2.3% |
| YousList | blocklist | hostname | 625 | 14 | 2.2% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 2.3K | 2.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 4.4K | 2.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 98 | 2.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.9K | 1.9% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 69 | 1.9% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 98 | 1.6% |
| Spam404 | blocklist | domain | 8.1K | 107 | 1.3% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 359 | 1.3% |
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 1 | 1.2% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 1 | 0.8% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 126 | 0.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 574 | 0.8% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 112 | 0.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 226 | 0.7% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 10 | 0.7% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 91 | 0.6% |
| Adaway | blocklist | hostname | 6.5K | 33 | 0.5% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.9K | 0.4% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4.3K | 0.4% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 5.0K | 0.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 114 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 144 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 20 | 0.2% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 723 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 274 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 2 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 3 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 4 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 4 | 0.0% |

</details>

---

### HaGeZi DNS TIF Mini

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 128.5K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| RPiList_specials-phishing | blocklist | adguard | 150.4K | 57.5K | 38.2% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 74.9K | 35.0% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.5K | 727 | 29.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 61.3K | 7.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 4.0K | 6.2% |
| EasyList | blocklist | adguard | 68.7K | 3.4K | 5.0% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 47 | 3.6% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 1.1K | 3.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 4.4K | 2.2% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 10 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 112 | 0.7% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 91 | 0.6% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 4 | 0.3% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 3 | 0.2% |
| Easy Privacy | blocklist | adguard | 56.2K | 34 | 0.1% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 1 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 2 | 0.1% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 3 | 0.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |

</details>

---

### HaGeZi Encrypted DNS Servers

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 3.6K | Targets: 6 | Unique: 698 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 2.9K | 17.6% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 2 | 0.0% |

</details>

---

### HaGeZi Encrypted DNS Servers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.6K | Targets: 12 | Unique: 0 | Conflicts: 9</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1.1K | 90.5% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2.9K | 17.6% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 6 | 0.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 3 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 41 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 9 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 26 | 0.0% |

</details>

---

### HaGeZi Gambling Only Domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 704.2K | Targets: 39 | Unique: 690.3K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1.2K | 42.9% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 2.6K | 7.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 3.7K | 3.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 723 | 0.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 1.1K | 0.5% |
| HaGeZi Pro | blocklist | domain | 235.0K | 914 | 0.4% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.6K | 0.3% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 294 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 19 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 1 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 121 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 654 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 6 | 0.1% |
| kadantiscam | blocklist | domain | 61.9K | 82 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 14 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 17 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 17 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 289 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 24 | 0.1% |
| phishing_army | blocklist | domain | 150.9K | 28 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 26 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 24 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 29 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 8 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 23 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 433 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 6 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 3 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 3 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 8 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 4 | 0.0% |

</details>

---

### HaGeZi Microsoft Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 400 | Targets: 15 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Dan Pollock's List | blocklist | hostname | 13.1K | 48 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 33 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 10 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 44 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 70 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 26 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 139 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 346 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 21 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 10 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 25 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 57 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 20 | 0.0% |

</details>

---

### HaGeZi Most Abused TLDs

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 446 | Targets: 1 | Unique: 444 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 2 | 0.0% |

</details>

---

### HaGeZi Pro

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 235.0K | Targets: 69 | Unique: 0 | Conflicts: 38</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 361 | 99.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.6K | 99.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 55.8K | 86.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 346 | 86.5% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 299 | 84.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 315 | 84.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.9K | 82.5% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 537 | 79.2% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| hufilter | blocklist | hostname | 92 | 64 | 69.6% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 59 | 60.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 73 | 58.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 96.0K | 44.9% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 80.9K | 39.9% |
| hkamran80_smarttv | blocklist | domain | 294 | 114 | 38.8% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.9K | 36.8% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 9.9K | 31.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 8.4K | 31.0% |
| YousList | blocklist | hostname | 625 | 191 | 30.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 35.5K | 27.7% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 122 | 25.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 49.9K | 24.6% |
| Adaway | blocklist | hostname | 6.5K | 1.6K | 24.5% |
| WaLLy3K | blocklist | domain | 351 | 77 | 21.9% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2.3K | 15.3% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 2.3K | 14.5% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9.7K | 12.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 12.3K | 12.7% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 4.6K | 12.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1.6K | 12.3% |
| Spam404 | blocklist | domain | 8.1K | 828 | 10.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 44 | 8.8% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 1.1K | 7.5% |
| kadantiscam | blocklist | domain | 61.9K | 4.4K | 7.0% |
| tranco | allowlist | domain_top | 500 | 31 | 6.2% |
| phishing_army | blocklist | domain | 150.9K | 7.1K | 4.7% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 6.8K | 2.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 5.0K | 2.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 30 | 2.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 101 | 2.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 90 | 2.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 55 | 1 | 1.8% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 188 | 1.6% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 61 | 1.6% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 61 | 1.6% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 90 | 1.5% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 278 | 1.5% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 91 | 1.5% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 203 | 1.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 41 | 1.1% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 3 | 1.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 176 | 1.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 24 | 0.9% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 825 | 0.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 6 | 0.8% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 478 | 0.8% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 569 | 0.7% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 133 | 0.5% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.8K | 0.4% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 5 | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3.8K | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 24 | 0.3% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 506 | 0.2% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2.4K | 0.2% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 914 | 0.1% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 38 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 2 | 0.0% |

</details>

---

### HaGeZi Xiaomi Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 364 | Targets: 14 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| HaGeZi Pro | blocklist | domain | 235.0K | 361 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 21 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 109 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 22 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 16 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 87 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 24 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 3 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 8 | 0.0% |

</details>

---

### HaGeZi_DoH

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.5K | Targets: 9 | Unique: 0 | Conflicts: 32</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 1.4K | 82.5% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 25 | 37.9% |
| DoH_IP_list | blocklist | ipv4 | 731 | 78 | 10.7% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 88 | 1.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 32 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 32 | 0.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 3 | 0.0% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 14 | 0.0% |

</details>

---

### HaGeZi_TIF

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 35.3K | Targets: 30 | Unique: 0 | Conflicts: 37</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | ipv4 | 5 | 5 | 100.0% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 1.4K | 81.0% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 1.4K | 78.6% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 208 | 75.9% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 1.2K | 65.7% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 2.8K | 55.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 506 | 51.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 3.5K | 35.8% |
| Greensnow | blocklist | ipv4 | 2.4K | 853 | 35.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 4.7K | 31.2% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 5.3K | 30.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 6.0K | 28.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 4.9K | 27.5% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 3.7K | 26.7% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 3.3K | 23.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 10.4K | 18.0% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 5 | 10.9% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 103 | 8.7% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 61 | 6.4% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 7 | 5.5% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 62 | 5.0% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 95 | 3.7% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 295 | 1.7% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 37 | 0.3% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 14 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 37 | 0.3% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 6 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 515 | 0.2% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 1 | 0.0% |

</details>

---

### hkamran80_smarttv

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 294 | Targets: 23 | Unique: 0 | Conflicts: 8</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 4 | 1.1% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 23 | 0.6% |
| WaLLy3K | blocklist | domain | 351 | 2 | 0.6% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 3 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 21 | 0.3% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 1 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 30 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 20 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 21 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 45 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 53 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 17 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 15 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 114 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 21 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 104 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 96 | 0.0% |

</details>

---

### hufilter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 92 | Targets: 24 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 8 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 79 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 11 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 70 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 79 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 16 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 11 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 31 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 14 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 64 | 0.0% |

</details>

---

### iam-py-test_my-filters-001-antitypo

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 833 | Targets: 3 | Unique: 827 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 4 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 1 | 0.0% |

</details>

---

### jarelllama_Scam-Blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 468.7K | Targets: 54 | Unique: 427.0K | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| FakeWebshopListHUN | blocklist | domain | 8.2K | 3.2K | 39.4% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 3.6K | 32.4% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 692 | 11.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 12 | 9.6% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 1.1K | 6.7% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 10.8K | 4.5% |
| hufilter | blocklist | hostname | 92 | 4 | 4.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 166 | 3.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 118 | 2.0% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 9 | 1.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 514 | 1.9% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 76 | 1.7% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1.9K | 1.5% |
| YousList | blocklist | hostname | 625 | 7 | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 2.3K | 1.1% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 1.8K | 0.8% |
| phishing_army | blocklist | domain | 150.9K | 1.0K | 0.7% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 26 | 0.7% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 115 | 0.6% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 627 | 0.6% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 98 | 0.5% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4.5K | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 723 | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 5.2K | 0.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 34 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 34 | 0.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 4 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 124 | 0.3% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 185 | 0.3% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1.6K | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 70 | 0.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 175 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 17 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 30 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 18 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 261 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 4 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 50 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 20 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 62 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 5 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| kadantiscam | blocklist | domain | 61.9K | 38 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 47 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 182 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 3 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 7 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |

</details>

---

### kadantiscam

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 61.9K | Targets: 40 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 45.5K | 46.8% |
| phishing_army | blocklist | domain | 150.9K | 28.3K | 18.7% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 16.1K | 12.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 14.7K | 6.9% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 792 | 4.9% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 4.4K | 1.9% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 1 | 0.4% |
| Spam404 | blocklist | domain | 8.1K | 22 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 9 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 58 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 25 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 14 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 67 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 175 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 14 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 116 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 29 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 13 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 26 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 19 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 4 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 5 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 7 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 15 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 11 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 122 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 84 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 38 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 12 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 82 | 0.0% |

</details>

---

### Korlabs_UrlShortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 499 | Targets: 31 | Unique: 0 | Conflicts: 23</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 65 | 15.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 175 | 3.8% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 128 | 2.1% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 7 | 1.0% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 10 | 0.6% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 49 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 19 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 3 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 3 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 3 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 5 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 3 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 44 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 10 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 5 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 20 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 46 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 14 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5 | 0.0% |

</details>

---

### local_adg_blocklist

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 7 | Targets: 4 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 64.4K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 2 | 0.0% |

</details>

---

### local_ai_allowlist

<details>
<summary>List Type: allowlist | Source Type: ipv4 | Total: 52 | Targets: 1 | Unique: 0 | Conflicts: 52</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_blocklist | blocklist | ipv4_from_domain | 52 | 52 | 100.0% |

</details>

---

### local_ai_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 24 | Targets: 5 | Unique: 0 | Conflicts: 26</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_blocklist | blocklist | domain | 24 | 24 | 100.0% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |

</details>

---

### local_ai_blocklist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 52 | Targets: 1 | Unique: 0 | Conflicts: 52</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_allowlist | allowlist | ipv4_from_domain | 52 | 52 | 100.0% |

</details>

---

### local_ai_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 24 | Targets: 5 | Unique: 0 | Conflicts: 28</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_allowlist | allowlist | domain | 24 | 24 | 100.0% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |

</details>

---

### local_domain_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 7 | Targets: 21 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 5 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 3 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 6 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 2 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |

</details>

---

### local_miscellaneous_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 7 | Targets: 10 | Unique: 0 | Conflicts: 9</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_windows | allowlist | domain | 9 | 1 | 11.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1 | 0.0% |

</details>

---

### local_social_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 1 | Targets: 4 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

</details>

---

### local_source_domain_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 42 | Targets: 2 | Unique: 27 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 13 | 0.8% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |

</details>

---

### local_source_ipv4_allowlist

<details>
<summary>List Type: allowlist | Source Type: ipv4 | Total: 62 | Targets: 2 | Unique: 58 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 3 | 0.0% |

</details>

---

### Malicious URL Blocklist (URLHaus)

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 2.5K | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Big | blocklist | adguard | 213.7K | 1.7K | 0.8% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 266 | 0.7% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 727 | 0.6% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 2.5K | 0.3% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 2 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 150.4K | 3 | 0.0% |

</details>

---

### Maltrail_StaticTrails

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.3M | Targets: 59 | Unique: 168.9K | Conflicts: 27</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1.1M | 88.9% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 4.0K | 80.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 35 | 28.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5.0K | 27.5% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 23.6K | 22.7% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 4.6K | 17.0% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 50 | 10.5% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 19.5K | 8.1% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 11 | 6.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1.6K | 5.7% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 691 | 5.3% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1.9K | 5.2% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 5.0K | 3.9% |
| WaLLy3K | blocklist | domain | 351 | 12 | 3.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 539 | 3.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2.5K | 3.3% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 13 | 3.1% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 264 | 2.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 4.6K | 2.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 10 | 2.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 3.8K | 1.6% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1.3K | 1.4% |
| Spam404 | blocklist | domain | 8.1K | 110 | 1.4% |
| tranco | allowlist | domain_top | 500 | 7 | 1.4% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5.2K | 1.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 7 | 1.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 296 | 0.9% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 142 | 0.8% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 26 | 0.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1.2K | 0.6% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 314 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 3 | 0.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 26 | 0.4% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 63 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 26 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 15 | 0.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| phishing_army | blocklist | domain | 150.9K | 445 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 533 | 0.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 25 | 0.2% |
| kadantiscam | blocklist | domain | 61.9K | 122 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 13 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 10 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 43 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 433 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 37 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 99 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

</details>

---

### Maltrail_StaticTrails

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 219.8K | Targets: 35 | Unique: 208.2K | Conflicts: 9</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 4.4K | 86.4% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 23 | 50.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 5.7K | 33.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 4 | 6.1% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 8 | 2.9% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 6 | 1.8% |
| local_source_ipv4_allowlist | allowlist | ipv4 | 62 | 1 | 1.6% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 515 | 1.5% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 16 | 1.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 11 | 1.2% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 29 | 1.2% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 14 | 1.0% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 14 | 0.8% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 17 | 0.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 120 | 0.6% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 368 | 0.6% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 8 | 0.6% |
| Greensnow | blocklist | ipv4 | 2.4K | 13 | 0.5% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.7K | 46 | 0.5% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 50 | 0.4% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 8 | 0.4% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 63 | 0.4% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 4 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| DoH_IP_list | blocklist | ipv4 | 731 | 2 | 0.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 30 | 0.3% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 40 | 0.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 8 | 0.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 29 | 0.2% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 8 | 0.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 8 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 20 | 0.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 1 | 0.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 2 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 8 | 0.1% |

</details>

---

### Maltrail_StaticTrails_Domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.2M | Targets: 48 | Unique: 67.1K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.1M | 80.5% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 3.9K | 78.6% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5.0K | 27.4% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 16.6K | 16.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 18 | 14.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 50 | 10.5% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 2.0K | 7.4% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 16.8K | 7.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 635 | 4.9% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 55 | 2 | 3.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 4.3K | 3.4% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 998 | 2.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 617 | 2.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 3.0K | 1.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 980 | 1.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1.1K | 1.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 128 | 1.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4.5K | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 2.4K | 1.0% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 2 | 0.8% |
| Spam404 | blocklist | domain | 8.1K | 56 | 0.7% |
| WaLLy3K | blocklist | domain | 351 | 2 | 0.6% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 85 | 0.5% |
| phishing_army | blocklist | domain | 150.9K | 463 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 630 | 0.3% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 340 | 0.2% |
| kadantiscam | blocklist | domain | 61.9K | 116 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 18 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 654 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 20 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 182 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 13 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 92 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 9 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 7 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 21 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 17 | 0.0% |

</details>

---

### malware-filter_phishing-filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 16.1K | Targets: 29 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| phishing_army | blocklist | domain | 150.9K | 12.4K | 8.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 11.7K | 5.5% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 19 | 3.8% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 10 | 3.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 2.7K | 2.1% |
| kadantiscam | blocklist | domain | 61.9K | 792 | 1.3% |
| HaGeZi Pro | blocklist | domain | 235.0K | 2.3K | 1.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 260 | 0.7% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 23 | 0.5% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 19 | 0.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.1K | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 20 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 137 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 236 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 129 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 3 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 10 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 33 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 85 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 63 | 0.0% |

</details>

---

### OISD Blocklist Big

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 213.7K | Targets: 66 | Unique: 0 | Conflicts: 22</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 64.4K | 99.9% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.6K | 98.7% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 414 | 87.0% |
| hufilter | blocklist | hostname | 92 | 79 | 85.9% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 299 | 84.9% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 522 | 77.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 11.7K | 72.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.4K | 66.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 74.9K | 58.3% |
| phishing_army | blocklist | domain | 150.9K | 69.0K | 45.8% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| HaGeZi Pro | blocklist | domain | 235.0K | 96.0K | 40.9% |
| YousList | blocklist | hostname | 625 | 244 | 39.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 45 | 36.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 104 | 35.4% |
| WaLLy3K | blocklist | domain | 351 | 123 | 35.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.3K | 33.6% |
| Adaway | blocklist | hostname | 6.5K | 2.1K | 32.6% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 63.2K | 31.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 8.1K | 25.4% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 87 | 23.9% |
| kadantiscam | blocklist | domain | 61.9K | 14.7K | 23.8% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6.4K | 23.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 20.8K | 21.4% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 20 | 20.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 15.1K | 20.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 46.5K | 19.4% |
| Spam404 | blocklist | domain | 8.1K | 1.5K | 18.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.4K | 18.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 37.2K | 18.3% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 57 | 14.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 3.9K | 10.7% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.5K | 9.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 36 | 9.6% |
| tranco | allowlist | domain_top | 500 | 15 | 3.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 14 | 2.8% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 7 | 2.7% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 196 | 1.7% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 1.6K | 1.5% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 86 | 1.4% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 16 | 1.1% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 311 | 1.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 38 | 1.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 38 | 1.0% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 7 | 1.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 106 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 123 | 0.7% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 439 | 0.6% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 376 | 0.6% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 2.3K | 0.5% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 18 | 0.4% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 1.2K | 0.4% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 9 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 22 | 0.3% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 15 | 0.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 14 | 0.3% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 9 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 4.6K | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 3.0K | 0.2% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1.1K | 0.2% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 44 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 37 | 0.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 296 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 45 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 4 | 0.0% |

</details>

---

### OISD Blocklist Big

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 213.7K | Targets: 26 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 64.4K | 64.4K | 99.9% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.6K | 97.9% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 73.2% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.5K | 1.7K | 66.3% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 799 | 59.9% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 74.9K | 58.3% |
| EasyList | blocklist | adguard | 68.7K | 37.7K | 54.9% |
| RPiList_specials-phishing | blocklist | adguard | 150.4K | 67.8K | 45.1% |
| local_adg_blocklist | blocklist | adguard | 7 | 3 | 42.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 522 | 40.2% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 63.2K | 31.1% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 64 | 17.4% |
| Easy Privacy | blocklist | adguard | 56.2K | 6.2K | 11.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 3.9K | 10.7% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 68.6K | 7.9% |
| CJX Annoyance | blocklist | adguard | 1.8K | 53 | 2.9% |
| abpvn_hosts | blocklist | adguard | 1.0K | 28 | 2.7% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 35 | 2.4% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 16 | 1.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 62 | 0.8% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 123 | 0.7% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 9 | 0.3% |
| AdBlockID | blocklist | adguard | 3.8K | 9 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 37 | 0.2% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 7 | 0.1% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 1 | 0.1% |

</details>

---

### OISD Blocklist NSFW Small

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 16.5K | Targets: 37 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 5.2K | 8.6% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 5.7K | 7.5% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 11.2K | 5.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 23 | 1.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 21 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 52 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 18 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 211 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 203 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 54 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 95 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 112 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 113 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 123 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 10 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 17 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 17 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 7 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 22 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 18 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 4 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 7 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 7 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 31 | 0.0% |

</details>

---

### OISD Blocklist NSFW Small

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 16.5K | Targets: 10 | Unique: 15.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 23 | 1.6% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 113 | 0.1% |
| EasyList | blocklist | adguard | 68.7K | 67 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 95 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 112 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 123 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 54 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 10 | 0.0% |

</details>

---

### OISD Blocklist Small

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 64.4K | Targets: 62 | Unique: 0 | Conflicts: 17</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hufilter | blocklist | hostname | 92 | 79 | 85.9% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 522 | 77.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1.6K | 45.1% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 64.4K | 30.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 58.1K | 28.7% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 4.6K | 24.8% |
| HaGeZi Pro | blocklist | domain | 235.0K | 55.8K | 23.7% |
| quidsup_notrack-malware | blocklist | domain | 125 | 24 | 19.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 5.6K | 17.7% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 17 | 17.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 30.5K | 15.0% |
| YousList | blocklist | hostname | 625 | 83 | 13.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.3K | 12.3% |
| Adaway | blocklist | hostname | 6.5K | 696 | 10.6% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 26 | 7.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.1K | 7.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 25 | 6.2% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 22 | 6.0% |
| WaLLy3K | blocklist | domain | 351 | 18 | 5.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 15 | 5.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1.7K | 4.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 553 | 4.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 66 | 4.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.0K | 3.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 3.5K | 3.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 4.0K | 3.1% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 11 | 2.9% |
| tranco | allowlist | domain_top | 500 | 12 | 2.4% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 29 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 29 | 0.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 5 | 0.7% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 74 | 0.6% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 95 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 6 | 0.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 57 | 0.4% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 253 | 0.3% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 1.0K | 0.3% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 211 | 0.3% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 13 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 168 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 11 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 7 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 115 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 4 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 3 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 92 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 185 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 41 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 23 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 26 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 9 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 314 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 3 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 2 | 0.0% |

</details>

---

### OISD Blocklist Small

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 64.4K | Targets: 24 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 803 | 60.2% |
| EasyList | blocklist | adguard | 68.7K | 37.6K | 54.8% |
| local_adg_blocklist | blocklist | adguard | 7 | 3 | 42.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 522 | 40.2% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 64.4K | 30.1% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 58.1K | 28.6% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 42 | 11.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 1.7K | 4.6% |
| Easy Privacy | blocklist | adguard | 56.2K | 2.5K | 4.4% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 66 | 4.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 4.0K | 3.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 21 | 2.1% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 59 | 2.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 26 | 1.8% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 95 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 6 | 0.4% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 20 | 0.3% |
| CJX Annoyance | blocklist | adguard | 1.8K | 3 | 0.2% |
| AdBlockID | blocklist | adguard | 3.8K | 4 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 11 | 0.1% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.5K | 2 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 80 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 150.4K | 3 | 0.0% |

</details>

---

### OpenPhish_Feed

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 263 | Targets: 10 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| phishing_army | blocklist | domain | 150.9K | 255 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 10 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 3 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 7 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 7 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 6 | 0.0% |

</details>

---

### pexcn Torrent Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 85 | Targets: 6 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 85 | 72.0% |
| Torrent Trackers | blocklist | domain | 519 | 81 | 15.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |

</details>

---

### ph00lt0_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 36.6K | Targets: 76 | Unique: 166 | Conflicts: 166</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 701 | 19.6% |
| tranco | allowlist | domain_top | 500 | 82 | 16.4% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 55 | 9 | 16.4% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 47 | 13.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 58 | 12.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 49 | 9.8% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.3K | 8.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.5K | 8.3% |
| Adaway | blocklist | hostname | 6.5K | 520 | 8.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 10 | 8.0% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 7 | 7.1% |
| YousList | blocklist | hostname | 625 | 42 | 6.7% |
| hufilter | blocklist | hostname | 92 | 6 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 2.0K | 6.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 17 | 5.8% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 144 | 5.4% |
| WaLLy3K | blocklist | domain | 351 | 19 | 5.4% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 36 | 5.3% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 27 | 3.8% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 7 | 2.7% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1.7K | 2.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 10 | 2.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 42 | 2.5% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 10 | 2.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.4K | 2.2% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 2 | 2.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 279 | 2.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 4.6K | 1.9% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 518 | 1.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 3.9K | 1.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.4K | 1.8% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 260 | 1.6% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1.6K | 1.6% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 6 | 1.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 26 | 1.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 67 | 1.5% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 2.4K | 1.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 59 | 1.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1.1K | 0.9% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 3 | 0.8% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 165 | 0.6% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 476 | 0.5% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 2.6K | 0.4% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 17 | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 17 | 0.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 57 | 0.3% |
| phishing_army | blocklist | domain | 150.9K | 420 | 0.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 54 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 21 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 10 | 0.2% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 23 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.9K | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 998 | 0.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 3 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 7 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 281 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 96 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 5 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 79 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| kadantiscam | blocklist | domain | 61.9K | 67 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 124 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 77 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 60 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 3 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 9 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |

</details>

---

### ph00lt0_blocklist

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 36.6K | Targets: 24 | Unique: 24.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_adg_blocklist | blocklist | adguard | 7 | 2 | 28.6% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.5K | 266 | 10.6% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 72 | 5.4% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 36 | 2.8% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 1.7K | 2.6% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 7 | 1.9% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 3.9K | 1.8% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 26 | 1.6% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 2.4K | 1.2% |
| EasyList | blocklist | adguard | 68.7K | 667 | 1.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 25 | 0.9% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 1.1K | 0.9% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 11 | 0.7% |
| Easy Privacy | blocklist | adguard | 56.2K | 344 | 0.6% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 54 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 57 | 0.3% |
| RPiList_specials-phishing | blocklist | adguard | 150.4K | 417 | 0.3% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 1.5K | 0.2% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 2 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 2 | 0.0% |
| AdBlockID | blocklist | adguard | 3.8K | 1 | 0.0% |

</details>

---

### phishing_army

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 150.9K | Targets: 35 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 255 | 97.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 12.4K | 77.1% |
| kadantiscam | blocklist | domain | 61.9K | 28.3K | 45.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 57.8K | 45.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 69.0K | 32.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 71.4K | 29.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 21.7K | 22.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 20 | 4.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 7.1K | 3.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 420 | 1.1% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 870 | 0.8% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 26 | 0.6% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 18 | 0.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.0K | 0.2% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 1 | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 30 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 7 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 3 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 445 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 463 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 9 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 73 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 12 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 28 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |

</details>

---

### Public_DNS4

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 6.9K | Targets: 14 | Unique: 6.0K | Conflicts: 28</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_list | blocklist | ipv4 | 731 | 558 | 76.3% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 34 | 51.5% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 88 | 6.0% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 86 | 5.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 28 | 0.2% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 28 | 0.2% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 1 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 2 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 2 | 0.0% |
| Greensnow | blocklist | ipv4 | 2.4K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 3 | 0.0% |

</details>

---

### quidsup_notrack-annoyance

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 352 | Targets: 17 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 290 | 17.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 142 | 4.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 76 | 0.4% |
| HaGeZi Pro | blocklist | domain | 235.0K | 299 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 296 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 47 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 299 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 47 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 67 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 145 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 241 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 26 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |

</details>

---

### quidsup_notrack-malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 125 | Targets: 26 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 9 | 0.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 46 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 13 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 18 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 10 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 14 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 4 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 29 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 20 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 12 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 24 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 7 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 26 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 73 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 35 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 7 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 45 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 28 | 0.0% |

</details>

---

### quidsup_notrack-tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.2K | Targets: 54 | Unique: 0 | Conflicts: 50</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 577 | 16.1% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| WaLLy3K | blocklist | domain | 351 | 35 | 10.0% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 8 | 8.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 33 | 8.2% |
| tranco | allowlist | domain_top | 500 | 37 | 7.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| Adaway | blocklist | hostname | 6.5K | 433 | 6.6% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.2K | 6.3% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1.3K | 3.5% |
| YousList | blocklist | hostname | 625 | 21 | 3.4% |
| hufilter | blocklist | hostname | 92 | 3 | 3.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 913 | 2.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 10 | 2.7% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 2 | 2.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 318 | 2.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 12 | 1.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.7K | 1.8% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1.1K | 1.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 6 | 1.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 189 | 1.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 10 | 1.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 991 | 1.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1.2K | 1.3% |
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 1 | 1.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 2.1K | 1.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 2.3K | 1.0% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 1 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 26 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 26 | 0.7% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 1.5K | 0.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 154 | 0.6% |
| Torrent Trackers | blocklist | domain | 519 | 2 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 585 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 4 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 126 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 6 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 25 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 25 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 6 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 22 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 7 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 7 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 30 | 0.0% |

</details>

---

### RedDragonWebDesign_block-everything

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 681 | Targets: 1 | Unique: 680 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EasyList | blocklist | adguard | 68.7K | 1 | 0.0% |

</details>

---

### RPiList_specials-malware

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 863.0K | Targets: 17 | Unique: 598.8K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.5K | 2.5K | 99.0% |
| RPiList_specials-phishing | blocklist | adguard | 150.4K | 129.9K | 86.4% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 61.3K | 47.7% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 68.6K | 32.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 1.5K | 4.1% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 8 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 3 | 0.2% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 2 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 14 | 0.1% |
| EasyList | blocklist | adguard | 68.7K | 43 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 10 | 0.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 1 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 80 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 226 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.2K | 3 | 0.0% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 1 | 0.0% |

</details>

---

### RPiList_specials-phishing

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 150.4K | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 57.5K | 44.7% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 67.8K | 31.7% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 129.9K | 15.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 417 | 1.1% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.5K | 3 | 0.1% |
| EasyList | blocklist | adguard | 68.7K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 12 | 0.0% |

</details>

---

### Rutgers_DROP

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.9K | Targets: 22 | Unique: 0 | Conflicts: 10</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 274 | 94 | 34.3% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 248 | 14.0% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 234 | 13.0% |
| Greensnow | blocklist | ipv4 | 2.4K | 187 | 7.7% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1.1K | 6.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 348 | 3.6% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 1.2K | 3.5% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 27 | 2.7% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 399 | 2.3% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 261 | 1.9% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 217 | 1.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 680 | 1.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 40 | 0.8% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 1 | 0.8% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 16 | 0.6% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 52 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 27 | 0.2% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 10 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 10 | 0.1% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 1 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 12 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |

</details>

---

### ScriptzTeam_BadIPS

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.6K | Targets: 16 | Unique: 2.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 274 | 59 | 21.5% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 56 | 3.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 55 | 3.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 16 | 0.9% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 54 | 0.4% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 75 | 0.4% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 95 | 0.3% |
| Greensnow | blocklist | ipv4 | 2.4K | 7 | 0.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 139 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 16 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 8 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 17 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 2 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 8 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 5 | 0.0% |

</details>

---

### Sefinek_Known_Bots_IP

<details>
<summary>List Type: allowlist | Source Type: ipv4 | Total: 11.5K | Targets: 22 | Unique: 0 | Conflicts: 12.8K</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 11.5K | 100.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 11.5K | 100.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 16 | 24.2% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 752 | 4.3% |
| DoH_IP_list | blocklist | ipv4 | 731 | 22 | 3.0% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 32 | 2.2% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 33 | 1.9% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 154 | 0.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 7 | 0.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 10 | 0.5% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 28 | 0.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 55 | 0.4% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 53 | 0.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 30 | 0.3% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 37 | 0.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 1 | 0.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 21 | 0.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 1 | 0.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 42 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 10 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |

</details>

---

### Sentinel_Greylist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 9.8K | Targets: 26 | Unique: 0 | Conflicts: 30</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 198 | 19.9% |
| Greensnow | blocklist | ipv4 | 2.4K | 466 | 19.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 348 | 18.6% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 46 | 16.8% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 722 | 14.1% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 2.1K | 11.8% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 3.5K | 9.9% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1.2K | 7.9% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 1.1K | 7.8% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 1.6K | 7.6% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 4.0K | 6.9% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 1.1K | 6.2% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 794 | 5.8% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 41 | 3.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 31 | 1.7% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 31 | 1.7% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 2 | 1.6% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 15 | 1.6% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 8 | 0.7% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 91 | 0.5% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 30 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 30 | 0.3% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 2 | 0.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 2 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 30 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 2 | 0.0% |

</details>

---

### ShadowWhisperer's Dating List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.5K | Targets: 19 | Unique: 1.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Social | blocklist | hostname | 3.8K | 12 | 0.3% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 12 | 0.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 23 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 6 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 16 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 10 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 14 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 4 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 30 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 16 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 10 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 20 | 0.0% |

</details>

---

### ShadowWhisperer's Dating List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.5K | Targets: 8 | Unique: 1.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist NSFW Small | blocklist | adguard | 16.5K | 23 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 6 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 10 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 10 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 16 | 0.0% |

</details>

---

### ShadowWhisperer_Allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 719 | Targets: 39 | Unique: 380 | Conflicts: 266</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_windows | allowlist | domain | 9 | 1 | 11.1% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 1 | 5.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 56 | 3.3% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| tranco | allowlist | domain_top | 500 | 10 | 2.0% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 6 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 7 | 1.4% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 2 | 1.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 3 | 1.0% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| WaLLy3K | blocklist | domain | 351 | 3 | 0.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 2 | 0.5% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 20 | 0.5% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 20 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 11 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 27 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 14 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 1 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 5 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 31 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 7 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 16 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 27 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 2 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 2 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 10 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Ads

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 31.8K | Targets: 53 | Unique: 0 | Conflicts: 20</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 488 | 29.9% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 980 | 27.4% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 155 | 22.9% |
| WaLLy3K | blocklist | domain | 351 | 54 | 15.4% |
| YousList | blocklist | hostname | 625 | 92 | 14.7% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 47 | 13.4% |
| hufilter | blocklist | hostname | 92 | 11 | 12.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2.0K | 10.9% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 5.6K | 8.7% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 7 | 7.1% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 26 | 6.9% |
| hkamran80_smarttv | blocklist | domain | 294 | 20 | 6.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 26 | 6.5% |
| Adaway | blocklist | hostname | 6.5K | 409 | 6.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 913 | 6.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 7 | 5.6% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 2.0K | 5.5% |
| HaGeZi Pro | blocklist | domain | 235.0K | 9.9K | 4.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 8.0K | 4.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 8.0K | 4.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 8.1K | 3.8% |
| tranco | allowlist | domain_top | 500 | 19 | 3.8% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 365 | 2.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.8K | 2.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 2.0K | 2.0% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 4 | 1.0% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 3 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 15 | 0.4% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 15 | 0.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 52 | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 226 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 173 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 134 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 15 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 206 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 13 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 70 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 5 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 19 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 20 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 7 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 296 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 14 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 15 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 12 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Adult

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 217.4K | Targets: 32 | Unique: 164.8K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 11.2K | 67.8% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 18.3K | 29.9% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 20.4K | 26.5% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 2 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 459 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 77 | 0.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 506 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 115 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 274 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 202 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 104 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 70 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 10 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 296 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 15 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 52 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| phishing_army | blocklist | domain | 150.9K | 3 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 182 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 19 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 24 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 5 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 4 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 99 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 5 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 182 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 26 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 27.2K | Targets: 43 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 46 | 36.8% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 40 | 5.9% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3.3K | 5.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 6.7K | 5.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 8.4K | 3.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 6.4K | 3.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 524 | 2.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.6K | 1.8% |
| YousList | blocklist | hostname | 625 | 11 | 1.8% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 3.2K | 1.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 50 | 1.4% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 4 | 1.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 154 | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 165 | 0.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 67 | 0.5% |
| Spam404 | blocklist | domain | 8.1K | 30 | 0.4% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 33 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 244 | 0.3% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 164 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 127 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 14 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 514 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 617 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 14 | 0.1% |
| kadantiscam | blocklist | domain | 61.9K | 58 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 10 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.6K | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 34 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 114 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 7 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 15 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 29 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 9 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 4 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 17 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Scam

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.2K | Targets: 29 | Unique: 4.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 897 | 0.9% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 25 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 14 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 21 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 144 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 142 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 692 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 10 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 86 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 13 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 4 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 7 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 14 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 90 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 12 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 6 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |

</details>

---

### ShadowWhisperer_UrlShortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.0K | Targets: 26 | Unique: 1.2K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4.1K | 90.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 128 | 25.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 16 | 3.8% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 59 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 19 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 98 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 9 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 9 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 118 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 9 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 26 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 91 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 15 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 18 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 7 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 5 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 2 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |

</details>

---

### Sinfonietta_Adult

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 61.2K | Targets: 43 | Unique: 0 | Conflicts: 3</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Porn | blocklist | hostname | 76.8K | 61.2K | 79.6% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 5.2K | 31.8% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 18.3K | 8.4% |
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 2 | 2.4% |
| YousList | blocklist | hostname | 625 | 11 | 1.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 63 | 1.8% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 2 | 1.7% |
| Torrent Trackers | blocklist | domain | 519 | 9 | 1.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 876 | 1.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 14 | 1.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 122 | 0.9% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 141 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 615 | 0.6% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 134 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 563 | 0.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 211 | 0.3% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 13 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 14 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 376 | 0.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 478 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 79 | 0.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 9 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 114 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 274 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 22 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 1 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 29 | 0.1% |
| kadantiscam | blocklist | domain | 61.9K | 11 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 17 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 47 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 37 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 13 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 6 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 19 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |

</details>

---

### Sinfonietta_Gambling

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 2.7K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 2.7K | 2.8% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 144 | 0.4% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1.2K | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 24 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 18 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 9 | 0.0% |

</details>

---

### Sinfonietta_Social

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.8K | Targets: 34 | Unique: 0 | Conflicts: 92</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 3.8K | 100.0% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| tranco | allowlist | domain_top | 500 | 28 | 5.6% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 20 | 2.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 30 | 1.8% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 12 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 14 | 0.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 42 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 26 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 38 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 17 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 15 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 77 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 35 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 29 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 32 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 61 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |

</details>

---

### Spam404

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 8.1K | Targets: 30 | Unique: 5.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 1.5K | 0.7% |
| HaGeZi Pro | blocklist | domain | 235.0K | 828 | 0.4% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 14 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 20 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 107 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 52 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 30 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 18 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 16 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 110 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 17 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 22 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 3 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 7 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 21 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 4 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 5 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 11 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 56 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 1 | 0.0% |

</details>

---

### spamhaus_drop

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 1.8K | Targets: 2 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | cidr_ipv4 | 1.8K | 1.8K | 99.0% |
| Firehol_level1 | blocklist | cidr_ipv4 | 4.6K | 1.6K | 34.1% |

</details>

---

### Stamparm_Blackbook

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 18.1K | Targets: 25 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 2.4K | 47.9% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 17.6K | 7.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1.1K | 0.9% |
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 2 | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 5.0K | 0.4% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5.0K | 0.4% |
| HaGeZi Pro | blocklist | domain | 235.0K | 278 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 134 | 0.1% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 4 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 17 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 20 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 17 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 44 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 115 | 0.0% |

</details>

---

### StevenBlack_Fake_Gambling

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 97.1K | Targets: 67 | Unique: 0 | Conflicts: 76</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2.7K | 100.0% |
| Adaway | blocklist | hostname | 6.5K | 6.5K | 99.7% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3.6K | 99.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 13.0K | 99.3% |
| local_domain_blocklist | blocklist | domain | 7 | 6 | 85.7% |
| kadantiscam | blocklist | domain | 61.9K | 45.5K | 73.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 145 | 41.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 7.6K | 41.0% |
| YousList | blocklist | hostname | 625 | 241 | 38.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 20.7K | 27.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 399 | 24.4% |
| WaLLy3K | blocklist | domain | 351 | 84 | 23.9% |
| hkamran80_smarttv | blocklist | domain | 294 | 53 | 18.0% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 70 | 17.5% |
| quidsup_notrack-malware | blocklist | domain | 125 | 20 | 16.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 897 | 14.5% |
| phishing_army | blocklist | domain | 150.9K | 21.7K | 14.4% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 46 | 12.3% |
| hufilter | blocklist | hostname | 92 | 11 | 12.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 14.2K | 11.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 20.8K | 9.7% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 9 | 9.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.2K | 8.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 13.2K | 6.5% |
| tranco | allowlist | domain_top | 500 | 32 | 6.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 2.0K | 6.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3.5K | 5.4% |
| HaGeZi Pro | blocklist | domain | 235.0K | 12.3K | 5.3% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 33 | 4.9% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 16 | 4.4% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1.6K | 4.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 31 | 4.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 5.0K | 2.5% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 353 | 2.3% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 615 | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 703 | 0.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 244 | 0.9% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 129 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 32 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 32 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 11 | 0.7% |
| Spam404 | blocklist | domain | 8.1K | 52 | 0.6% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1.3K | 0.5% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 3.7K | 0.5% |
| OpenPhish_Feed | blocklist | domain_http_url | 263 | 1 | 0.4% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 809 | 0.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 4 | 0.3% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 15 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 40 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 14 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 31 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 252 | 0.2% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.3K | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1.1K | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 7 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 74 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 20 | 0.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 175 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 4 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 104 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 9 | 0.0% |

</details>

---

### StevenBlack_Porn

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 76.8K | Targets: 46 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 61.2K | 100.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 5.7K | 34.8% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 20.4K | 9.4% |
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 2 | 2.4% |
| hufilter | blocklist | hostname | 92 | 2 | 2.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 71 | 2.0% |
| YousList | blocklist | hostname | 625 | 12 | 1.9% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 2 | 1.7% |
| Torrent Trackers | blocklist | domain | 519 | 9 | 1.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 958 | 1.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 16 | 1.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 133 | 1.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 157 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 703 | 0.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 173 | 0.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 253 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 669 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 96 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 342 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 14 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 25 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 439 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 16 | 0.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 569 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 34 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 1 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 144 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 9 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 8 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 21 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 43 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 13 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 42 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 50 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 14 | 0.0% |

</details>

---

### StevenBlack_Social

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.8K | Targets: 34 | Unique: 0 | Conflicts: 92</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 3.8K | 100.0% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| tranco | allowlist | domain_top | 500 | 28 | 5.6% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 20 | 2.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 30 | 1.8% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 12 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 14 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 42 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 26 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 17 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 77 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 32 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 35 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 29 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 61 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 15 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 38 | 0.0% |

</details>

---

### ThreatFox_Hostfile

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 27.2K | Targets: 26 | Unique: 16.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 476 | 66 | 13.9% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 55 | 3 | 5.5% |
| quidsup_notrack-malware | blocklist | domain | 125 | 2 | 1.6% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 1.6K | 1.5% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 518 | 1.4% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 4 | 0.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 359 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 4.6K | 0.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 13 | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2.0K | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 573 | 0.2% |
| HaGeZi Pro | blocklist | domain | 235.0K | 133 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 311 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 20 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 131 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 5 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 6 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 30 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 24 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 7 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 5 | 0.0% |

</details>

---

### ThreatView_Domain_High-Confidence

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 55 | Targets: 5 | Unique: 37 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 3 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 9 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 3 | 0.0% |

</details>

---

### ThreatView_IP_HighConfidence

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 14.3K | Targets: 27 | Unique: 0 | Conflicts: 55</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4 | 17.5K | 7.0K | 40.0% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 398 | 32.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 4.6K | 30.8% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 4.0K | 29.3% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 242 | 13.6% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 228 | 12.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 217 | 11.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 1.1K | 11.5% |
| Greensnow | blocklist | ipv4 | 2.4K | 274 | 11.3% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 107 | 10.8% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 2.1K | 10.3% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 3.3K | 9.4% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 473 | 9.2% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 1.4K | 7.9% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 3.8K | 6.6% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 16 | 5.8% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 4 | 3.1% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 12 | 1.3% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 13 | 1.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 16 | 0.6% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 55 | 0.5% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 55 | 0.5% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 44 | 0.3% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 1 | 0.3% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 5 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 20 | 0.0% |

</details>

---

### TogoFire_AD_Settings_whitelist

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 1.8K | Targets: 1 | Unique: 1.5K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DandelionSprout_AdGuardHome_Whitelist | allowlist | adguard | 285 | 245 | 86.0% |

</details>

---

### Torrent Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 519 | Targets: 10 | Unique: 304 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 81 | 95.3% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 109 | 92.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 9 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 9 | 0.0% |

</details>

---

### tranco

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 500 | Targets: 45 | Unique: 0 | Conflicts: 532</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_mac | allowlist | domain | 11 | 3 | 27.3% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| local_ai_blocklist | blocklist | domain | 24 | 3 | 12.5% |
| local_ai_allowlist | allowlist | domain | 24 | 3 | 12.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 123 | 7.3% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 1 | 5.6% |
| local_source_domain_allowlist | allowlist | domain | 42 | 2 | 4.8% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 3 | 3.1% |
| hufilter | blocklist | hostname | 92 | 2 | 2.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 6 | 1.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 10 | 1.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 4 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 6 | 1.2% |
| WaLLy3K | blocklist | domain | 351 | 4 | 1.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 30 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 28 | 0.7% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 28 | 0.7% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| YousList | blocklist | hostname | 625 | 2 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 19 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 36 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 37 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 82 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 10 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 19 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 3 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 6 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 1 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 27 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 7 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 32 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 12 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 31 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 15 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 34 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 33 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 2 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 4 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 4 | 0.0% |

</details>

---

### Ukrainian Ad Filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.5K | Targets: 8 | Unique: 1.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EasyList | blocklist | adguard | 68.7K | 49 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 35 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 26 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 11 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 863.0K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 30 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.2K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 128.5K | 3 | 0.0% |

</details>

---

### Ukrainian Privacy Filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 368 | Targets: 11 | Unique: 27 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 5 | 0.4% |
| Easy Privacy | blocklist | adguard | 56.2K | 164 | 0.3% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 42 | 0.1% |
| Easy Privacy | allowlist | adguard | 863 | 1 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 64 | 0.0% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 53 | 0.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 7 | 0.0% |

</details>

---

### URLHaus (Abuse.ch)

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 476 | Targets: 13 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 386 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 58 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 414 | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 66 | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 230 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 122 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 9 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 23 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 50 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 50 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |

</details>

---

### USOM-Blocklists-ips

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 17.2K | Targets: 34 | Unique: 9.8K | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 5 | 10.9% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 284 | 5.5% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 47 | 4.0% |
| BlockListDE_Strong | blocklist | ipv4 | 274 | 7 | 2.6% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 5.7K | 2.6% |
| Firehol_GPF_Comics | blocklist | ipv4 | 954 | 20 | 2.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.8K | 91 | 0.9% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 3 | 0.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 993 | 9 | 0.9% |
| Firehol_Botscout_1d | blocklist | ipv4 | 127 | 1 | 0.8% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 295 | 0.8% |
| Greensnow | blocklist | ipv4 | 2.4K | 16 | 0.7% |
| BruteforceBlocker | blocklist | ipv4_find | 1.8K | 13 | 0.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.8K | 13 | 0.7% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 433 | 0.7% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 30 | 0.6% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 12 | 0.6% |
| BlockListDE_Brute | blocklist | ipv4 | 1.2K | 8 | 0.6% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 62 | 0.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 107 | 0.5% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 69 | 0.4% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 59 | 0.3% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 8 | 0.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.3K | 44 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 47 | 0.3% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 5 | 0.2% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 3 | 0.2% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 3 | 0.2% |
| Public_DNS4 | blocklist | ipv4 | 6.9K | 3 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 4 | 0.0% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.7K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 4 | 0.0% |

</details>

---

### Viriback_Dump

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.1K | Targets: 12 | Unique: 375 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 3 | 6.5% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 4.4K | 2.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 284 | 1.6% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 17.6K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.8K | 4 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 14 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 7 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 17.5K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 13.7K | 3 | 0.0% |
| Greensnow | blocklist | ipv4 | 2.4K | 1 | 0.0% |

</details>

---

### Viriback_Dump

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 5.0K | Targets: 16 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2.4K | 13.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2.1K | 0.9% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 3.9K | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 4.0K | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 193 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 77 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 14 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 101 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 166 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 13 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 3 | 0.0% |

</details>

---

### VXVault_URLList

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 46 | Targets: 7 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 13.7K | 46 | 0.3% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 3 | 0.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 23 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 5 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 35.3K | 5 | 0.0% |

</details>

---

### WaLLy3K

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 351 | Targets: 32 | Unique: 0 | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| YousList | blocklist | hostname | 625 | 9 | 1.4% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| Adaway | blocklist | hostname | 6.5K | 54 | 0.8% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 2 | 0.7% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 18 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 3 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 83 | 0.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 1 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 54 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 35 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 20 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 81 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 171 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 84 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 19 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 123 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 1 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 18 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 36 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 7 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 12 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 77 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |

</details>

---

### Warui_Adhosts

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 75.8K | Targets: 64 | Unique: 0 | Conflicts: 90</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Adaway | blocklist | hostname | 6.5K | 6.4K | 97.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.6K | 73.0% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| YousList | blocklist | hostname | 625 | 231 | 37.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.2K | 33.5% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 2 | 28.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3.6K | 27.7% |
| WaLLy3K | blocklist | domain | 351 | 81 | 23.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 20.7K | 21.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 67 | 19.0% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 60 | 16.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 45 | 15.3% |
| hufilter | blocklist | hostname | 92 | 14 | 15.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 186 | 11.4% |
| quidsup_notrack-malware | blocklist | domain | 125 | 14 | 11.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 44 | 11.0% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 9 | 9.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 15.1K | 7.1% |
| tranco | allowlist | domain_top | 500 | 34 | 6.8% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 991 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 1.8K | 5.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 10.8K | 5.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3.0K | 4.6% |
| HaGeZi Pro | blocklist | domain | 235.0K | 9.7K | 4.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 1.4K | 3.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 27 | 3.8% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 25 | 3.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 8 | 2.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 3.2K | 1.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 25 | 1.5% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 876 | 1.4% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 958 | 1.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 41 | 1.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 41 | 1.1% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 137 | 0.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 127 | 0.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 574 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| Spam404 | blocklist | domain | 8.1K | 21 | 0.3% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 7 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 2.5K | 0.2% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 17 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 75 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 360 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 22 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 980 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 62 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 24 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 15 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 9 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 33 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 52 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 2 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 41 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 1 | 0.0% |

</details>

---

### YousList

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 625 | Targets: 32 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| WaLLy3K | blocklist | domain | 351 | 9 | 2.6% |
| Adaway | blocklist | hostname | 6.5K | 111 | 1.7% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 198 | 1.1% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 108 | 0.8% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 3 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 26 | 0.7% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 92 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 231 | 0.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 2 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 241 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 419 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 83 | 0.1% |
| HaGeZi Pro | blocklist | domain | 235.0K | 191 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 244 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 21 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 152 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 42 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 11 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 12 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 14 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 5 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 5 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 7 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 1 | 0.0% |

</details>

---

### YousList-AdGuard

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 7.4K | Targets: 7 | Unique: 7.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 20 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.6K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 203.3K | 39 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.2K | 10 | 0.0% |
| EasyList | blocklist | adguard | 68.7K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.7K | 62 | 0.0% |

</details>

---

### youtube_GoodbyeAds

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 97.6K | Targets: 22 | Unique: 97.2K | Conflicts: 10</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| WaLLy3K | blocklist | domain | 351 | 7 | 2.0% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 3 | 1.0% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| YousList | blocklist | hostname | 625 | 5 | 0.8% |
| Adaway | blocklist | hostname | 6.5K | 28 | 0.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 50 | 0.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 52 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 4 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 75 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 74 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 7 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 9 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 39 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 8 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 45 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| HaGeZi Pro | blocklist | domain | 235.0K | 38 | 0.0% |

</details>

---

### Yoyo Adservers-Hosts

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.6K | Targets: 60 | Unique: 0 | Conflicts: 43</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 142 | 40.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 393 | 24.1% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2.0K | 10.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 23 | 7.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 9 | 7.2% |
| tranco | allowlist | domain_top | 500 | 30 | 6.0% |
| WaLLy3K | blocklist | domain | 351 | 18 | 5.1% |
| hufilter | blocklist | hostname | 92 | 4 | 4.3% |
| YousList | blocklist | hostname | 625 | 26 | 4.2% |
| HaGeZi Apple Tracker | blocklist | domain | 98 | 4 | 4.1% |
| Adaway | blocklist | hostname | 6.5K | 268 | 4.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 577 | 3.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 97.1K | 3.6K | 3.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2.6K | 3.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 425 | 3.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.8K | 980 | 3.1% |
| HaGeZi Microsoft Tracker | blocklist | domain | 400 | 11 | 2.8% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1.6K | 2.5% |
| ph00lt0_blocklist | blocklist | domain | 36.6K | 701 | 1.9% |
| AdGuard Base filter | blocklist | domain_adguard | 678 | 13 | 1.9% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 11 | 1.5% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 5 | 1.4% |
| HaGeZi Pro | blocklist | domain | 235.0K | 2.9K | 1.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.4K | 1.2% |
| HaGeZi Amazon Tracker | blocklist | domain | 375 | 4 | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.7K | 2.4K | 1.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 202.5K | 1.6K | 0.8% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 3 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 14 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 14 | 0.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 50 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 71 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 128.5K | 69 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.2K | 20 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 63 | 0.1% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 394.5K | 8 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 217.4K | 5 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 104.0K | 6 | 0.0% |
| kadantiscam | blocklist | domain | 61.9K | 9 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.5K | 8 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.1K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 15 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| phishing_army | blocklist | domain | 150.9K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 704.2K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 296.9K | 30 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 27.2K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 26 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 8 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |

</details>

---

### Yoyo AdServers-IPList

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 8.7K | Targets: 4 | Unique: 8.6K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 1 | 0.1% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 46 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.2K | 1 | 0.0% |

</details>

---

## About

This overlap analysis is automatically generated by the [DNS Toolkit](https://github.com/phani-kb/dns-toolkit) to help understand relationships between different DNS sources.

**Note:** Per-source percentages are computed as (overlap_count / source_total_count) × 100. In `Overlap with Other Sources` table the displayed Overlap % is computed relative to the target (overlap_count / target_total_count) × 100.

