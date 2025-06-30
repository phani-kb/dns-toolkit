# DNS Toolkit - Detailed Overlap Analysis

This document provides comprehensive overlap analysis between different DNS sources, showing how entries are shared across blocklists and allowlists.

**Last Updated:** 2026-12-06 03:00:58 UTC

## How to read this analysis

- Unique Entries (same list type): number of entries found only in this source when compared with other sources of the same list type (blocklist vs. blocklist, allowlist vs. allowlist). If this is `0` the source is fully covered by other sources of the same list type.
- Conflicts (cross-list overlaps): entries from this source that also appear in sources of a different list type (for example an entry present in a blocklist and an allowlist). Conflicts may indicate data mismatches.
- Overlap % (in the table): shown relative to the target source (overlap_count / target_total_count). High values mean the target is largely covered by this source.
- High overlap with low Unique: the source is mostly redundant and can be deprioritized or disabled.
- Low overlap with high Unique: the source contributes unique entries and may be valuable to keep.

## Overview

| Metric | Value |
|--------|-------|
| Total Sources Analyzed | 163 |
| Total Entries Analyzed | 9.4M |

**Sources by List Type:**

| List Type | Count |
|-----------|-------|
| allowlist | 21 |
| blocklist | 142 |

**Sources by Type:**

| Source Type | Count |
|-------------|-------|
| adguard | 34 |
| cidr_ipv4 | 3 |
| domain | 87 |
| ipv4 | 39 |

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
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.4K | 67.6% |
| YousList | blocklist | hostname | 625 | 419 | 67.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 11.3K | 60.8% |
| WaLLy3K | blocklist | domain | 351 | 171 | 48.7% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 30.7K | 47.7% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 311 | 46.1% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 165 | 43.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 586 | 35.9% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 34 | 34.3% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 139 | 34.2% |
| hufilter | blocklist | hostname | 92 | 31 | 33.7% |
| hkamran80_smarttv | blocklist | domain | 294 | 96 | 32.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 111 | 26.9% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 3.7K | 24.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 7.2K | 23.7% |
| quidsup_notrack-malware | blocklist | domain | 125 | 29 | 23.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 50.5K | 21.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.6K | 20.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 37.3K | 18.7% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 37.8K | 17.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2.5K | 16.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 4.7K | 15.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 13.2K | 14.7% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 10.8K | 14.2% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 4.4K | 11.9% |
| tranco | allowlist | domain_top | 500 | 33 | 6.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 5.1K | 3.8% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 142 | 2.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 16 | 2.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 77 | 2.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 77 | 2.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 217 | 1.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 19 | 1.3% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 3.3K | 1.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 563 | 0.9% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 669 | 0.9% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 18 | 0.7% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 26 | 0.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 3 | 0.7% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 67 | 0.6% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 139 | 0.5% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 457 | 0.4% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 21 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 42 | 0.3% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 450 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 16 | 0.2% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 1 | 0.2% |
| kadantiscam | blocklist | domain | 52.7K | 84 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 723 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 32 | 0.2% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 11 | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 211 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 5 | 0.1% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 429 | 0.1% |
| phishing_army | blocklist | domain | 146.9K | 76 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 630 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.2K | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 124 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 3 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 39 | 0.0% |

</details>

---

### abpvn_hosts

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.0K | Targets: 8 | Unique: 932 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| EasyList | blocklist | adguard | 66.4K | 1 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.1K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 29 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 22 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 36 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 1 | 0.0% |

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
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 6.5K | 7.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 6 | 6.1% |
| hufilter | blocklist | hostname | 92 | 5 | 5.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 17 | 4.5% |
| tranco | allowlist | domain_top | 500 | 19 | 3.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 404 | 3.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 433 | 2.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 10 | 2.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.9K | 2.4% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 10 | 1.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 11 | 1.5% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 520 | 1.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 409 | 1.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 745 | 1.2% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 4 | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 2.4K | 1.1% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 3 | 0.7% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 25 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 25 | 0.7% |
| HaGeZi Pro | blocklist | domain | 234.8K | 1.6K | 0.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 90 | 0.6% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1.0K | 0.5% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 5 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 26 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 14 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 50 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 35 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 28 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 16 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 14 | 0.0% |

</details>

---

### AdBlockID

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 92 | Targets: 8 | Unique: 31 | Conflicts: 60</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | allowlist | adguard | 215 | 1 | 0.5% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 3 | 0.2% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 10 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 5 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.1K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 35 | 0.0% |
| EasyList | blocklist | adguard | 66.4K | 5 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 1 | 0.0% |

</details>

---

### AdGuard Base filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.3K | Targets: 15 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 64.4K | 525 | 0.8% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 670 | 0.3% |
| EasyList | blocklist | adguard | 66.4K | 120 | 0.2% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 530 | 0.2% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 36 | 0.1% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 9 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.1K | 44 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 3 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 58 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 8 | 0.0% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.4K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 2 | 0.0% |

</details>

---

### AdGuard Base filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 675 | Targets: 27 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 525 | 0.8% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 146 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 13 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 57 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 651 | 0.3% |
| YousList | blocklist | hostname | 625 | 2 | 0.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 46 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 530 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 311 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 547 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 10 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 12 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 36 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 2 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 4 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 33 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 7 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 58 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |

</details>

---

### AdGuard CNAME Mail Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 365.8K | Targets: 14 | Unique: 365.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 429 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 3 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 9 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 4 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 4 | 0.0% |

</details>

---

### AdGuard CNAME Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 293.9K | Targets: 22 | Unique: 172.5K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 105.7K | 53.1% |
| hufilter | blocklist | hostname | 92 | 16 | 17.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2.3K | 15.5% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 585 | 3.8% |
| HaGeZi Pro | blocklist | domain | 234.8K | 5.5K | 2.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1.0K | 1.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.3K | 1.6% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 809 | 0.9% |
| Adaway | blocklist | hostname | 6.5K | 50 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 30 | 0.8% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 206 | 0.7% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 75 | 0.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 1.3K | 0.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 2 | 0.5% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 360 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 43 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 60 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 22 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |

</details>

---

### AdGuard DNS filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 199.8K | Targets: 26 | Unique: 0 | Conflicts: 204</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardSDNSFilter_exceptions | allowlist | adguard | 207 | 203 | 98.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 92.6% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 59.2K | 91.9% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 1.2K | 87.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 74.1% |
| EasyList | blocklist | adguard | 66.4K | 46.8K | 70.5% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 670 | 51.8% |
| Easy Privacy | blocklist | adguard | 56.1K | 28.9K | 51.5% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 64.5K | 30.2% |
| local_adg_blocklist | blocklist | adguard | 7 | 2 | 28.6% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 53 | 14.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 2.4K | 6.5% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 6.0K | 4.5% |
| abpvn_hosts | blocklist | adguard | 1.0K | 22 | 2.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 30 | 2.0% |
| AdBlockID | allowlist | adguard | 92 | 1 | 1.1% |
| AdBlockID | blocklist | adguard | 3.8K | 35 | 0.9% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.4K | 10 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 113 | 0.7% |
| CJX Annoyance | blocklist | adguard | 1.8K | 9 | 0.5% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 39 | 0.5% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 10 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 2 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 225 | 0.0% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.4K | 1 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 146.5K | 11 | 0.0% |

</details>

---

### AdGuard DNS filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 199.1K | Targets: 67 | Unique: 0 | Conflicts: 39</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | domain_adguard | 675 | 651 | 96.4% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.5K | 93.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 59.2K | 91.9% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 296 | 84.1% |
| hufilter | blocklist | hostname | 92 | 70 | 76.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1.6K | 45.2% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 105.7K | 36.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 79.7K | 33.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 64.5K | 30.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5.0K | 26.9% |
| YousList | blocklist | hostname | 625 | 150 | 24.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 28 | 22.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 6.8K | 22.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 37.3K | 18.4% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 17 | 17.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 4.5K | 15.4% |
| Adaway | blocklist | hostname | 6.5K | 1.0K | 15.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2.1K | 13.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1.8K | 11.8% |
| WaLLy3K | blocklist | domain | 351 | 36 | 10.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 2.4K | 6.5% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 25 | 6.1% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 21 | 5.5% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 5.0K | 5.5% |
| tranco | allowlist | domain_top | 500 | 27 | 5.4% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 20 | 4.9% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 6.0K | 4.5% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.2K | 4.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 550 | 4.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 10 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 35 | 0.9% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 35 | 0.9% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 113 | 0.7% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 10 | 0.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 45 | 0.4% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 342 | 0.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 274 | 0.4% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 183 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 11 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 10 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 2 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 7 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 261 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 197 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| kadantiscam | blocklist | domain | 52.7K | 28 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 10 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 340 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 3 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 3 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 6 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 11 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 533 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 103 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 8 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 32 | 0.0% |

</details>

---

### AdGuard Spyware Filter - Mobile

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.3K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 5 | 1.4% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 849 | 1.3% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 1.2K | 0.6% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 832 | 0.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 72 | 0.2% |
| Easy Privacy | blocklist | adguard | 56.1K | 77 | 0.1% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 4 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 2 | 0.0% |

</details>

---

### AdGuardSDNSFilter_exceptions

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 207 | Targets: 1 | Unique: 4 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | allowlist | adguard | 215 | 203 | 94.4% |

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
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1 | 0.0% |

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
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 10 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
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
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 2 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |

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
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 3 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 11 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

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
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 91.8% |
| Easy Privacy | blocklist | adguard | 56.1K | 2.0K | 3.6% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 2.0K | 1.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 2.0K | 0.9% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 25 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 59 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 1 | 0.0% |
| EasyList | blocklist | adguard | 66.4K | 1 | 0.0% |

</details>

---

### bigdargon_hostsVN

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 18.6K | Targets: 55 | Unique: 0 | Conflicts: 50</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.0K | 56.3% |
| Adaway | blocklist | hostname | 6.5K | 2.7K | 41.5% |
| YousList | blocklist | hostname | 625 | 198 | 31.7% |
| WaLLy3K | blocklist | domain | 351 | 83 | 23.6% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 90 | 23.6% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 76 | 21.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 206 | 12.6% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 12 | 12.1% |
| quidsup_notrack-malware | blocklist | domain | 125 | 13 | 10.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 30 | 10.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 7.6K | 8.5% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 57 | 8.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 6.2K | 8.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1.1K | 8.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.2K | 7.8% |
| tranco | allowlist | domain_top | 500 | 36 | 7.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 4.7K | 7.2% |
| hufilter | blocklist | hostname | 92 | 6 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 2.0K | 6.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 11.3K | 5.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 21 | 5.2% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 21 | 5.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1.5K | 4.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 6.9K | 3.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 6.4K | 3.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 5.0K | 2.5% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 604 | 2.0% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 14 | 1.9% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 42 | 1.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 42 | 1.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 631 | 0.5% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 57 | 0.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 141 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 157 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 4 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 1 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 8 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 52 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 16 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 142 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 14 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 5 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 25 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 27 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 43 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 98 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 7 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 9 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 9 | 0.0% |

</details>

---

### BinaryDefense_Banlist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 860 | Targets: 20 | Unique: 0 | Conflicts: 3</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 282 | 16 | 5.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 15 | 2.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 215 | 2.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 35 | 2.0% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 15 | 1.9% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 95 | 1.9% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 251 | 1.7% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 184 | 1.5% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 530 | 1.5% |
| Greensnow | blocklist | ipv4 | 1.9K | 28 | 1.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 245 | 1.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 173 | 1.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 403 | 0.7% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 90 | 0.6% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 84 | 0.6% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 9 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 4 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 3 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 3 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 2 | 0.0% |

</details>

---

### BlockListDE_Brute

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 963 | Targets: 19 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4 | 14.4K | 773 | 5.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 573 | 3.9% |
| Greensnow | blocklist | ipv4 | 1.9K | 58 | 3.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 22 | 1.9% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 3 | 1.1% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 10 | 1.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 116 | 0.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 45 | 0.5% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 117 | 0.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 106 | 0.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 10 | 0.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 1 | 0.2% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 1 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 19 | 0.1% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 2 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 4 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 12 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 7 | 0.0% |

</details>

---

### BlockListDE_Strong

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 282 | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 119 | 6.9% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 33 | 4.2% |
| Greensnow | blocklist | ipv4 | 1.9K | 48 | 2.6% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 61 | 2.4% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 14 | 2.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 16 | 1.9% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 218 | 1.5% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 225 | 0.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 55 | 0.6% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 256 | 0.4% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 3 | 0.3% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 10 | 0.2% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 22 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 24 | 0.2% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 17 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 14 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 9 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 1 | 0.0% |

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
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 271 | 0.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 4 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 35 | 0.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 180 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 21 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 187 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 68 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 2 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 34 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 4 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 4 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 4 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 40 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 264 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 128 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 35 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 45 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 49 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 4 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 8 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 17 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 67 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 1 | 0.0% |

</details>

---

### Blocklists UT1 Malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 240.0K | Targets: 48 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17.6K | 97.2% |
| phishing_army | blocklist | domain | 146.9K | 75.2K | 51.2% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 213 | 45.5% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 2.1K | 42.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 45.2K | 33.7% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 49.0K | 23.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 992 | 7.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 7 | 5.6% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 3.2K | 3.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 10.8K | 2.3% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 573 | 2.2% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 267 | 1.7% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 19.5K | 1.5% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 16.8K | 1.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1.3K | 1.4% |
| HaGeZi Pro | blocklist | domain | 234.8K | 2.6K | 1.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 288 | 0.8% |
| WaLLy3K | blocklist | domain | 351 | 2 | 0.6% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 49 | 0.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 119 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| kadantiscam | blocklist | domain | 52.7K | 171 | 0.3% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 15 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 3 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 1 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 211 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 25 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 12 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 11 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 103 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 40 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 33 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 12 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 4 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 14 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 24 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 296 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 6 | 0.0% |

</details>

---

### Blocklists UT1 Shortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 4.6K | Targets: 33 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 4.1K | 68.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 175 | 35.1% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 61 | 14.6% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 5 | 0.7% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 8 | 0.5% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 67 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 99 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 22 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 19 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 91 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 76 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 27 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 26 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 15 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 11 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 7 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 5 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 4 | 0.0% |

</details>

---

### Borestad_AbuseIPDB_S100_3d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 57.7K | Targets: 33 | Unique: 6.0K | Conflicts: 42</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 282 | 256 | 90.8% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 712 | 60.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 2.5K | 49.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 403 | 46.9% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 4.2K | 44.9% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 5.8K | 38.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 659 | 38.2% |
| Greensnow | blocklist | ipv4 | 1.9K | 697 | 37.3% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 4.1K | 33.6% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 7.2K | 31.8% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 247 | 31.7% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 5.3K | 29.4% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 9.9K | 28.8% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 4.1K | 28.5% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 3.9K | 26.8% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 145 | 23.0% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 4 | 20.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 20 | 14.9% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 111 | 11.6% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 106 | 11.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 139 | 5.4% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 17 | 5.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4_cidr_expand | 80 | 4 | 5.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 424 | 2.5% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 11 | 2.2% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 42 | 1.7% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 267 | 1.5% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 42 | 0.4% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 42 | 0.4% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 368 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 7 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 3 | 0.0% |

</details>

---

### Boutetnico_URL_Shorteners

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 418 | Targets: 23 | Unique: 205 | Conflicts: 23</summary>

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
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 4 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 13 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 2 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 10 | 0.0% |

</details>

---

### BruteforceBlocker

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 778 | Targets: 22 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 604 | 95.9% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 33 | 11.7% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 697 | 5.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 81 | 4.7% |
| Greensnow | blocklist | ipv4 | 1.9K | 41 | 2.2% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 313 | 2.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 15 | 1.7% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 450 | 1.3% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 15 | 0.6% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 82 | 0.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 50 | 0.5% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 64 | 0.4% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 247 | 0.4% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 10 | 0.2% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 1 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 17 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 24 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 4 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 2 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 2 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 5 | 0.0% |

</details>

---

### CF_Torrent_Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 117 | Targets: 6 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| pexcn Torrent Trackers | blocklist | domain_url | 82 | 82 | 100.0% |
| Torrent Trackers | blocklist | domain | 519 | 112 | 21.6% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1 | 0.0% |

</details>

---

### CINSScore_BadGuys_Army

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 15.0K | Targets: 23 | Unique: 0 | Conflicts: 15</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 12.2K | 9.3K | 76.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 5.9K | 40.3% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 251 | 29.2% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 4.1K | 18.3% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 4.4K | 12.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 1.1K | 12.0% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 64 | 10.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 5.8K | 10.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 1.6K | 9.2% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 64 | 8.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 409 | 8.0% |
| Greensnow | blocklist | ipv4 | 1.9K | 46 | 2.5% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 245 | 1.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 27 | 1.6% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 1 | 0.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 44 | 0.3% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 22 | 0.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 15 | 0.1% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 1 | 0.1% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 1 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 15 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 24 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 1 | 0.0% |

</details>

---

### CJX Annoyance

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.8K | Targets: 7 | Unique: 1.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 9 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.1K | 4 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 4 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 53 | 0.0% |

</details>

---

### cyberhost_malware-blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 103.2K | Targets: 47 | Unique: 49.0K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 1.7K | 6.6% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 24 | 5.1% |
| quidsup_notrack-malware | blocklist | domain | 125 | 5 | 4.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 5 | 3.2% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 23.6K | 1.8% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 77 | 1.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 2.1K | 1.6% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 16.6K | 1.4% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 511 | 1.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 168 | 1.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3.2K | 1.3% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 145 | 0.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 1.7K | 0.8% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 134 | 0.7% |
| phishing_army | blocklist | domain | 146.9K | 969 | 0.7% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 169 | 0.6% |
| HaGeZi Pro | blocklist | domain | 234.8K | 842 | 0.4% |
| OpenPhish_Feed | blocklist | domain_http_url | 290 | 1 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 251 | 0.3% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 35 | 0.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 167 | 0.3% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 25 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 457 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 6 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 18 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 1 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 40 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 27 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 627 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 183 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 5 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 13 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 2 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 5 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 70 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 19 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 12 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 10 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 289 | 0.0% |

</details>

---

### Dan Pollock's List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 13.1K | Targets: 53 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| YousList | blocklist | hostname | 625 | 108 | 17.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 13.0K | 14.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 424 | 11.9% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 48 | 11.8% |
| Adaway | blocklist | hostname | 6.5K | 404 | 6.2% |
| WaLLy3K | blocklist | domain | 351 | 20 | 5.7% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.1K | 5.7% |
| hufilter | blocklist | hostname | 92 | 5 | 5.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 19 | 5.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.6K | 4.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| hkamran80_smarttv | blocklist | domain | 294 | 9 | 3.1% |
| tranco | allowlist | domain_top | 500 | 10 | 2.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.6K | 1.3% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 9 | 1.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 9 | 1.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 364 | 1.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 189 | 1.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 2.5K | 1.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 576 | 0.9% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 279 | 0.8% |
| HaGeZi Pro | blocklist | domain | 234.8K | 1.6K | 0.7% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 992 | 0.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 368 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 550 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 20 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 168 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 73 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 122 | 0.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 24 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 133 | 0.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 691 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 2 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 50 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 4 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 13 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 635 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 15 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 75 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 8 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 7 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 34 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 25 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 15 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |

</details>

---

### DandelionSprout-Anti-Malware-List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 14.0K | Targets: 7 | Unique: 13.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | adguard | 1.3K | 9 | 0.7% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 4 | 0.5% |
| HaGeZi Most Abused TLDs | blocklist | adguard | 446 | 2 | 0.4% |
| EasyList | blocklist | adguard | 66.4K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 7 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 1 | 0.0% |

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
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.2K | Targets: 19 | Unique: 218 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 5 | 25.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 6 | 4.5% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 22 | 2.3% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 712 | 1.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 4 | 0.4% |
| Greensnow | blocklist | ipv4 | 1.9K | 7 | 0.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 47 | 0.3% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 76 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 25 | 0.2% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 32 | 0.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 1 | 0.0% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 1 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 3 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 1 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 16 | 0.0% |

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
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.7K | Targets: 9 | Unique: 39 | Conflicts: 32</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 1.4K | 95.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 25 | 37.9% |
| DoH_IP_list | blocklist | ipv4 | 731 | 80 | 10.9% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 81 | 1.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 32 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 32 | 0.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 14 | 0.0% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.7K | 1 | 0.0% |

</details>

---

### DoH_IP_blocklists

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.2K | Targets: 9 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 1.1K | 29.8% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 875 | 5.4% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 5 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |

</details>

---

### DoH_IP_list

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 731 | Targets: 7 | Unique: 0 | Conflicts: 22</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 26 | 39.4% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 558 | 8.8% |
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
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 2.9K | 80.2% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 57 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 99 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 10 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.1K | 2 | 0.0% |
| EasyList | blocklist | adguard | 66.4K | 3 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 8 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 32 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 14 | 0.0% |

</details>

---

### DoH_VPN_Proxy_Bypass

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 16.3K | Targets: 38 | Unique: 11.5K | Conflicts: 12</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 2.9K | 80.2% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 875 | 73.3% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 1 | 5.6% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 57 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 178 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 15 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 99 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 9 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 539 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 8 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 32 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 13 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 20 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 6 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 4 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 9 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 18 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 42 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 10 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 5 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 5 | 0.0% |

</details>

---

### DShield

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.1K | Targets: 23 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 5.1K | 28.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 5.1K | 22.7% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 95 | 11.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 826 | 8.9% |
| Greensnow | blocklist | ipv4 | 1.9K | 138 | 7.4% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 1.7K | 4.8% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 2.5K | 4.4% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 10 | 3.5% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 409 | 2.7% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 324 | 2.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 11 | 1.7% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 10 | 1.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 18 | 1.0% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 10 | 1.0% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 9 | 0.9% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 31 | 0.2% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 21 | 0.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 3 | 0.1% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 31 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 1 | 0.0% |

</details>

---

### Easy Privacy

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 56.1K | Targets: 19 | Unique: 13.8K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | allowlist | adguard | 1 | 1 | 100.0% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 92.4% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 74.2% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 164 | 44.6% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 28.9K | 14.5% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 77 | 5.8% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 2.7K | 4.2% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 44 | 3.4% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 6.4K | 3.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 344 | 0.9% |
| CJX Annoyance | blocklist | adguard | 1.8K | 4 | 0.2% |
| abpvn_hosts | blocklist | adguard | 1.0K | 2 | 0.2% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 3 | 0.2% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 10 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 73 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 3 | 0.0% |
| AdBlockID | blocklist | adguard | 3.8K | 1 | 0.0% |
| EasyList | blocklist | adguard | 66.4K | 11 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 2 | 0.0% |

</details>

---

### EasyList

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 66.4K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 64.4K | 37.2K | 57.7% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 46.8K | 23.4% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 37.9K | 17.7% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 120 | 9.3% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 4.8K | 3.6% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 49 | 3.3% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 666 | 1.8% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 2 | 0.5% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 67 | 0.4% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 11 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.4K | 2 | 0.1% |
| RedDragonWebDesign_block-everything | blocklist | adguard | 681 | 1 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 5 | 0.1% |
| RPiList_specials-phishing | blocklist | adguard | 146.5K | 1 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 42 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.1K | 11 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 3 | 0.0% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 1 | 0.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |

</details>

---

### EmergingThreats_CompromisedIPs

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 630 | Targets: 22 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BruteforceBlocker | blocklist | ipv4_find | 778 | 604 | 77.6% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 14 | 5.0% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 586 | 4.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 37 | 2.1% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 15 | 1.7% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 150 | 1.0% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 301 | 0.9% |
| Greensnow | blocklist | ipv4 | 1.9K | 14 | 0.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 49 | 0.5% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 55 | 0.4% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 64 | 0.4% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 145 | 0.3% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 11 | 0.2% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 1 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 28 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 17 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 4 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 2 | 0.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 2 | 0.0% |

</details>

---

### ET_fwip

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5 | Targets: 1 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 5 | 0.0% |

</details>

---

### ET_fwip

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 1.8K | Targets: 2 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| spamhaus_drop | blocklist | cidr_ipv4 | 1.8K | 1.8K | 99.8% |
| Firehol_level1 | blocklist | cidr_ipv4 | 4.6K | 1.6K | 34.2% |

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
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 11 | 2.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 10 | 2.0% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 3 | 1.6% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 3 | 0.3% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 6 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 8 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 9 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 42 | 0.1% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 11 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 5 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 1 | 0.0% |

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
| Public_DNS4 | blocklist | ipv4 | 6.3K | 33 | 0.5% |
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
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 15 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 25 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 14 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 22 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 14 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 7 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 21 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 22 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |

</details>

---

### Firehol_Botscout_1d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 134 | Targets: 9 | Unique: 79 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 6 | 0.5% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 1 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 13 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 8 | 0.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 1 | 0.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 20 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 1 | 0.0% |

</details>

---

### Firehol_CleanTalk

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 494 | Targets: 7 | Unique: 472 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 2 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 11 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 1 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 4 | 0.0% |

</details>

---

### Firehol_CleanTalk_Top20

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 20 | Targets: 7 | Unique: 6 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 5 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 1 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 1 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 4 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 1 | 0.0% |

</details>

---

### Firehol_GPF_Comics

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 957 | Targets: 21 | Unique: 602 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 35 | 1.4% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 10 | 1.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 1 | 0.7% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 2 | 0.6% |
| Greensnow | blocklist | ipv4 | 1.9K | 10 | 0.5% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 4 | 0.3% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 55 | 0.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 9 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 111 | 0.2% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 14 | 0.2% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 26 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 18 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 11 | 0.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 2 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 8 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 22 | 0.1% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 10 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 3 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |

</details>

---

### Firehol_level1

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 4.6K | Targets: 2 | Unique: 1.5K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| spamhaus_drop | blocklist | cidr_ipv4 | 1.8K | 1.6K | 89.8% |
| ET_fwip | blocklist | cidr_ipv4 | 1.8K | 1.6K | 89.0% |

</details>

---

### Firehol_level2

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 14.4K | Targets: 28 | Unique: 0 | Conflicts: 524</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DShield | blocklist | ipv4_range_expand | 5.1K | 5.1K | 100.0% |
| Greensnow | blocklist | ipv4 | 1.9K | 1.5K | 82.6% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 773 | 80.3% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 218 | 77.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 909 | 52.6% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 7.2K | 48.9% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 313 | 40.2% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 9.0K | 39.9% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 150 | 23.8% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 173 | 20.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 1.8K | 19.8% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 5.2K | 15.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1.6K | 11.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 13 | 9.7% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 5.3K | 9.2% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 524 | 4.6% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 524 | 4.6% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 468 | 3.8% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 88 | 3.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 26 | 2.7% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 32 | 2.7% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 26 | 1.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 66 | 0.4% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 42 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 3 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 57 | 0.0% |

</details>

---

### Firehol_level3

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 12.2K | Targets: 28 | Unique: 0 | Conflicts: 53</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 46 | 100.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 5.1K | 100.0% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 586 | 93.0% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 697 | 89.6% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 9.3K | 61.9% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 9.0K | 50.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 245 | 28.5% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 3.4K | 23.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 1.7K | 18.4% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 5.1K | 14.9% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 7.2K | 12.4% |
| Greensnow | blocklist | ipv4 | 1.9K | 187 | 10.0% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 22 | 7.8% |
| local_source_ipv4_allowlist | allowlist | ipv4 | 62 | 3 | 4.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 81 | 4.7% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 468 | 3.3% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 22 | 2.3% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 19 | 2.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 111 | 0.7% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 50 | 0.4% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 50 | 0.4% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 10 | 0.4% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 54 | 0.3% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 4 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 156 | 0.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 1 | 0.0% |

</details>

---

### Firehol_SocksProxy_7d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.5K | Targets: 12 | Unique: 2.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 72 | 21.5% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 35 | 3.7% |
| Greensnow | blocklist | ipv4 | 1.9K | 26 | 1.4% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 26 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 42 | 0.1% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 13 | 0.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 1 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 1 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 29 | 0.0% |

</details>

---

### Firehol_SSLProxies_1d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 335 | Targets: 6 | Unique: 235 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 72 | 2.9% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 2 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 17 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 6 | 0.0% |

</details>

---

### Frogeye-firstparty-trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.1K | Targets: 18 | Unique: 6.1K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 323 | 2.1% |
| Adaway | blocklist | hostname | 6.5K | 90 | 1.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.5K | 1.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1.8K | 0.9% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 2.3K | 0.8% |
| YousList | blocklist | hostname | 625 | 5 | 0.8% |
| WaLLy3K | blocklist | domain | 351 | 2 | 0.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 17 | 0.5% |
| HaGeZi Pro | blocklist | domain | 234.8K | 1.1K | 0.5% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 352 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 57 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 134 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 13 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 58 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 23 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 113 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 13 | 0.0% |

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
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 488 | 1.6% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 206 | 1.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1.5K | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 1.6K | 0.8% |
| HaGeZi Pro | blocklist | domain | 234.8K | 1.6K | 0.7% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 400 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 586 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 187 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 26 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 66 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 2 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 4 | 0.0% |

</details>

---

### GetAdmiral Domains Filter List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.6K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1.5K | 54.8% |
| Easy Privacy | blocklist | adguard | 56.1K | 1.5K | 2.7% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 1.6K | 0.8% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 1.5K | 0.8% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 66 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 26 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 1 | 0.0% |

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
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 13 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 4 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 13 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1 | 0.0% |

</details>

---

### Greensnow

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.9K | Targets: 23 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 282 | 48 | 17.0% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 1.5K | 10.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 133 | 7.7% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 58 | 6.0% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 41 | 5.3% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 28 | 3.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 262 | 2.8% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 138 | 2.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 14 | 2.2% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 611 | 1.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 259 | 1.4% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 697 | 1.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 158 | 1.1% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 10 | 1.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 26 | 1.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 187 | 0.8% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 18 | 0.7% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 7 | 0.6% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 41 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 46 | 0.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 15 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 13 | 0.0% |

</details>

---

### HaGeZi Amazon Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 381 | Targets: 18 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 4 | 1.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 90 | 0.5% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 17 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 19 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 46 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 165 | 0.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 334 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 60 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 31 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 36 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 6 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 21 | 0.0% |

</details>

---

### HaGeZi Apple Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 99 | Targets: 13 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 8 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 6 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 12 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 19 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 7 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 7 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 9 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 34 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 17 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 59 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 16 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9 | 0.0% |

</details>

---

### HaGeZi DNS TIF Mini

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 133.9K | Targets: 59 | Unique: 0 | Conflicts: 3</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 365 | 78.0% |
| phishing_army | blocklist | domain | 146.9K | 56.3K | 38.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 81.8K | 38.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 8.9K | 29.9% |
| kadantiscam | blocklist | domain | 52.7K | 12.8K | 24.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 27 | 21.6% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 45.2K | 18.8% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 2.8K | 17.5% |
| HaGeZi Pro | blocklist | domain | 234.8K | 39.1K | 16.6% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 12.0K | 13.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 48 | 9.6% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 58 | 8.6% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 5.5K | 8.6% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1.1K | 6.2% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 204 | 4.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 631 | 3.4% |
| YousList | blocklist | hostname | 625 | 21 | 3.4% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1.1K | 3.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 6.0K | 3.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 368 | 2.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5.1K | 2.5% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 153 | 2.5% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 271 | 2.4% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 99 | 2.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 72 | 2.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 2.1K | 2.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 100 | 1.7% |
| Spam404 | blocklist | domain | 8.1K | 117 | 1.4% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 338 | 1.3% |
| pexcn Torrent Trackers | blocklist | domain_url | 82 | 1 | 1.2% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| WaLLy3K | blocklist | domain | 351 | 3 | 0.9% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 133 | 0.9% |
| CF_Torrent_Trackers | blocklist | domain_url | 117 | 1 | 0.9% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 609 | 0.8% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 234 | 0.8% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 11 | 0.8% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 111 | 0.7% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 1 | 0.6% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 99 | 0.6% |
| Adaway | blocklist | hostname | 6.5K | 35 | 0.5% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 2.1K | 0.4% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4.4K | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 5.2K | 0.4% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 22 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 128 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 159 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 2 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 857 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 286 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 22 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 4 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 4 | 0.0% |

</details>

---

### HaGeZi DNS TIF Mini

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 133.9K | Targets: 21 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Big | blocklist | adguard | 213.6K | 81.8K | 38.3% |
| RPiList_specials-phishing | blocklist | adguard | 146.5K | 55.8K | 38.1% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.4K | 695 | 29.4% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 5.5K | 8.6% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 64.9K | 7.6% |
| EasyList | blocklist | adguard | 66.4K | 4.8K | 7.3% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 58 | 4.5% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 1.1K | 3.1% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 6.0K | 3.0% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.4K | 11 | 0.8% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 111 | 0.7% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 99 | 0.6% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 4 | 0.3% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 3 | 0.2% |
| Easy Privacy | blocklist | adguard | 56.1K | 73 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 2 | 0.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 4 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 2 | 0.1% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 1 | 0.1% |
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
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 2.9K | 17.8% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 9 | 0.0% |

</details>

---

### HaGeZi Encrypted DNS Servers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.6K | Targets: 12 | Unique: 0 | Conflicts: 9</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1.1K | 90.6% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2.9K | 17.8% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 6 | 0.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 41 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 26 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 9 | 0.0% |

</details>

---

### HaGeZi Gambling Only Domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 696.4K | Targets: 39 | Unique: 682.3K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1.2K | 43.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 2.6K | 7.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 3.8K | 4.2% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 1 | 0.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 857 | 0.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 1.1K | 0.5% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.6K | 0.4% |
| HaGeZi Pro | blocklist | domain | 234.8K | 838 | 0.4% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 289 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 15 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 6 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 296 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 26 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 17 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 21 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 638 | 0.1% |
| kadantiscam | blocklist | domain | 52.7K | 74 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 124 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 20 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 3 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 17 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 21 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 4 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 32 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 7 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 9 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 7 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 28 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 433 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |

</details>

---

### HaGeZi Microsoft Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 406 | Targets: 15 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Dan Pollock's List | blocklist | hostname | 13.1K | 48 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 10 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 354 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 33 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 21 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 139 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 70 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 44 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 26 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 20 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 24 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 10 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 57 | 0.0% |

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
<summary>List Type: blocklist | Source Type: domain | Total: 234.8K | Targets: 69 | Unique: 0 | Conflicts: 38</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.6K | 99.3% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 409 | 99.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 334 | 87.7% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 354 | 87.2% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 299 | 84.9% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 54.0K | 83.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3.0K | 83.4% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 547 | 81.0% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| hufilter | blocklist | hostname | 92 | 64 | 69.6% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 59 | 59.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 74 | 59.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 92.2K | 43.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 79.7K | 40.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 114 | 38.8% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.9K | 37.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 10.3K | 34.7% |
| YousList | blocklist | hostname | 625 | 192 | 30.7% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 39.1K | 29.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 8.6K | 28.3% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 121 | 25.9% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 50.5K | 24.9% |
| Adaway | blocklist | hostname | 6.5K | 1.6K | 24.7% |
| WaLLy3K | blocklist | domain | 351 | 77 | 21.9% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2.3K | 15.3% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 2.4K | 14.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 12.8K | 14.3% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9.9K | 13.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 4.6K | 12.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1.6K | 12.6% |
| Spam404 | blocklist | domain | 8.1K | 904 | 11.1% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 45 | 9.0% |
| kadantiscam | blocklist | domain | 52.7K | 4.6K | 8.8% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1.1K | 7.6% |
| tranco | allowlist | domain_top | 500 | 31 | 6.2% |
| phishing_army | blocklist | domain | 146.9K | 7.3K | 5.0% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 30 | 2.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 91 | 2.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 101 | 2.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 5.5K | 1.9% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 284 | 1.6% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 61 | 1.6% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 180 | 1.6% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 61 | 1.6% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 92 | 1.5% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 91 | 1.5% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 216 | 1.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2.6K | 1.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 178 | 1.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 41 | 1.1% |
| OpenPhish_Feed | blocklist | domain_http_url | 290 | 3 | 1.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 24 | 0.9% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 585 | 0.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 6 | 0.8% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 492 | 0.8% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 842 | 0.8% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 142 | 0.6% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 1 | 0.6% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.9K | 0.4% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 5 | 0.4% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 25 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 4.1K | 0.3% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 496 | 0.2% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2.4K | 0.2% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 838 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 41 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 2 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 1 | 0.0% |

</details>

---

### HaGeZi Xiaomi Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 412 | Targets: 14 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| HaGeZi Pro | blocklist | domain | 234.8K | 409 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 21 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 111 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 3 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 3 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 8 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 25 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 16 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 22 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 87 | 0.0% |

</details>

---

### HaGeZi_DoH

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.5K | Targets: 9 | Unique: 0 | Conflicts: 32</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 1.4K | 82.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 25 | 37.9% |
| DoH_IP_list | blocklist | ipv4 | 731 | 78 | 10.7% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 83 | 1.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 32 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 32 | 0.3% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 14 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 3 | 0.0% |

</details>

---

### HaGeZi_TIF

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 34.4K | Targets: 31 | Unique: 0 | Conflicts: 34</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | ipv4 | 5 | 5 | 100.0% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 225 | 79.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 1.2K | 69.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 530 | 61.6% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 450 | 57.8% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 301 | 47.8% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 8.0K | 46.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 3.6K | 38.7% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 5.2K | 36.1% |
| Greensnow | blocklist | ipv4 | 1.9K | 611 | 32.7% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1.7K | 32.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 4.4K | 29.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 4.6K | 25.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 3.5K | 23.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 5.1K | 22.7% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 2.7K | 22.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 9.9K | 17.1% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 117 | 12.1% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 5 | 10.9% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 76 | 6.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 55 | 5.7% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 117 | 4.6% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 4 | 3.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 299 | 1.8% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 13 | 0.5% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 13 | 0.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 34 | 0.3% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 1 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 34 | 0.3% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 519 | 0.2% |

</details>

---

### hkamran80_smarttv

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 294 | Targets: 23 | Unique: 0 | Conflicts: 8</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 4 | 1.0% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 23 | 0.6% |
| WaLLy3K | blocklist | domain | 351 | 2 | 0.6% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 3 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 21 | 0.3% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 1 | 0.2% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 30 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 20 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 21 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 45 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 53 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 21 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 13 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 104 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 114 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 96 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 17 | 0.0% |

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
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 8 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 83 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 14 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 11 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 16 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 81 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 31 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 70 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 64 | 0.0% |

</details>

---

### iam-py-test_my-filters-001-antitypo

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 833 | Targets: 3 | Unique: 827 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 4 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 1 | 0.0% |

</details>

---

### jarelllama_Scam-Blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 468.7K | Targets: 55 | Unique: 426.7K | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| FakeWebshopListHUN | blocklist | domain | 8.2K | 3.2K | 39.4% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 3.6K | 32.4% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 692 | 11.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 12 | 9.6% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 1.1K | 6.9% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 10.8K | 4.5% |
| hufilter | blocklist | hostname | 92 | 4 | 4.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 166 | 3.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 118 | 2.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 530 | 1.8% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 8 | 1.7% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 76 | 1.7% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 2.1K | 1.6% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 2.3K | 1.1% |
| YousList | blocklist | hostname | 625 | 7 | 1.1% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 1.9K | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 26 | 0.7% |
| phishing_army | blocklist | domain | 146.9K | 1.1K | 0.7% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 115 | 0.6% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 1 | 0.6% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 627 | 0.6% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 98 | 0.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 723 | 0.4% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4.5K | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 5.2K | 0.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 177 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 34 | 0.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 4 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 124 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 34 | 0.3% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1.6K | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 69 | 0.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 175 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 17 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 30 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 20 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 5 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 261 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 178 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 17 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 47 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 4 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 50 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 62 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| kadantiscam | blocklist | domain | 52.7K | 36 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 9 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 3 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |

</details>

---

### kadantiscam

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 52.7K | Targets: 40 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 37.0K | 41.1% |
| phishing_army | blocklist | domain | 146.9K | 23.7K | 16.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 12.8K | 9.5% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 12.1K | 5.6% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 766 | 4.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 4.6K | 2.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 9 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 22 | 0.3% |
| OpenPhish_Feed | blocklist | domain_http_url | 290 | 1 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 25 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 14 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 60 | 0.2% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 91 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 2 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 14 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 171 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 24 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 36 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 7 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 18 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 84 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 74 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 28 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 13 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 118 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 10 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 12 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 123 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 15 | 0.0% |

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
| ph00lt0_blocklist | blocklist | domain | 36.7K | 48 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 3 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 3 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 17 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 5 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 20 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 45 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 48 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 5 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 14 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 10 | 0.0% |

</details>

---

### local_adg_blocklist

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 7 | Targets: 4 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 3 | 0.0% |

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
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1 | 0.0% |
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
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1 | 0.0% |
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
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 5 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 2 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 5 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 3 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 6 | 0.0% |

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
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 1 | 0.0% |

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
| Firehol_level3 | blocklist | ipv4 | 12.2K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 1 | 0.0% |

</details>

---

### Malicious URL Blocklist (URLHaus)

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 2.4K | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 278 | 0.8% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 1.6K | 0.8% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 695 | 0.5% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 2.4K | 0.3% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 2 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 146.5K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 1 | 0.0% |

</details>

---

### Maltrail_StaticTrails

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 219.8K | Targets: 37 | Unique: 207.9K | Conflicts: 9</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 4.4K | 86.4% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 23 | 50.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 5.7K | 33.3% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 4 | 6.1% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 8 | 2.8% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 6 | 1.8% |
| local_source_ipv4_allowlist | allowlist | ipv4 | 62 | 1 | 1.6% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 257 | 1.5% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 519 | 1.5% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 16 | 1.4% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 12 | 1.2% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 29 | 1.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 10 | 1.0% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 14 | 0.9% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 14 | 0.8% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 1 | 0.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 156 | 0.7% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 17 | 0.7% |
| Greensnow | blocklist | ipv4 | 1.9K | 13 | 0.7% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 31 | 0.6% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 368 | 0.6% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 4 | 0.6% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 4 | 0.5% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.7K | 46 | 0.5% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 4 | 0.5% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 8 | 0.5% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 48 | 0.4% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 57 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| DoH_IP_list | blocklist | ipv4 | 731 | 2 | 0.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 32 | 0.3% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 43 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 30 | 0.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 24 | 0.2% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 8 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 8 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 8 | 0.1% |

</details>

---

### Maltrail_StaticTrails

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.3M | Targets: 60 | Unique: 167.6K | Conflicts: 27</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1.1M | 89.8% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 4.0K | 80.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 35 | 28.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5.0K | 27.5% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 23.6K | 22.9% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 5.3K | 20.8% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 42 | 9.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 19.5K | 8.1% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 11 | 6.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 2.0K | 5.5% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 1.6K | 5.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 691 | 5.3% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 5.2K | 3.9% |
| WaLLy3K | blocklist | domain | 351 | 12 | 3.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 539 | 3.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2.5K | 3.3% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 13 | 3.1% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 264 | 2.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 4.7K | 2.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 10 | 2.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 4.1K | 1.7% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1.3K | 1.5% |
| tranco | allowlist | domain_top | 500 | 7 | 1.4% |
| Spam404 | blocklist | domain | 8.1K | 110 | 1.4% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5.2K | 1.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 292 | 1.0% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 7 | 1.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 142 | 0.8% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 26 | 0.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1.2K | 0.6% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 1 | 0.6% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 299 | 0.5% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 62 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 15 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 26 | 0.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 26 | 0.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 3 | 0.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 533 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| phishing_army | blocklist | domain | 146.9K | 450 | 0.3% |
| kadantiscam | blocklist | domain | 52.7K | 123 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 25 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 37 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 13 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 433 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 43 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 9 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 98 | 0.0% |

</details>

---

### Maltrail_StaticTrails_Domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.2M | Targets: 48 | Unique: 55.1K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.1M | 80.5% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 3.9K | 78.6% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 59 | 37.6% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5.0K | 27.4% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 16.6K | 16.1% |
| quidsup_notrack-malware | blocklist | domain | 125 | 18 | 14.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 43 | 9.2% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 2.1K | 8.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 16.8K | 7.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 635 | 4.9% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 4.4K | 3.3% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1.1K | 3.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 629 | 2.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 3.1K | 1.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 980 | 1.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1.1K | 1.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 128 | 1.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4.5K | 1.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 2.4K | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| OpenPhish_Feed | blocklist | domain_http_url | 290 | 2 | 0.7% |
| Spam404 | blocklist | domain | 8.1K | 56 | 0.7% |
| WaLLy3K | blocklist | domain | 351 | 2 | 0.6% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 81 | 0.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 630 | 0.3% |
| phishing_army | blocklist | domain | 146.9K | 452 | 0.3% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 340 | 0.2% |
| kadantiscam | blocklist | domain | 52.7K | 118 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 177 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 638 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 13 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 18 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 18 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 94 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 21 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 7 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 17 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 9 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |

</details>

---

### malware-filter_phishing-filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 16.0K | Targets: 28 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| phishing_army | blocklist | domain | 146.9K | 12.4K | 8.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 12.3K | 5.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 17 | 3.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 2.8K | 2.1% |
| kadantiscam | blocklist | domain | 52.7K | 766 | 1.5% |
| HaGeZi Pro | blocklist | domain | 234.8K | 2.4K | 1.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 287 | 0.8% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 22 | 0.5% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 16 | 0.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.1K | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 22 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 145 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 267 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 125 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 81 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 3 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 32 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 62 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 3 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 11 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 2 | 0.0% |

</details>

---

### OISD Blocklist Big

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 213.6K | Targets: 26 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 64.4K | 63.7K | 98.9% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.6K | 98.2% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 73.4% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.4K | 1.6K | 68.2% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 832 | 62.6% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 81.8K | 61.1% |
| EasyList | blocklist | adguard | 66.4K | 37.9K | 57.0% |
| RPiList_specials-phishing | blocklist | adguard | 146.5K | 67.1K | 45.8% |
| local_adg_blocklist | blocklist | adguard | 7 | 3 | 42.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 530 | 41.0% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 64.5K | 32.3% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 65 | 17.7% |
| Easy Privacy | blocklist | adguard | 56.1K | 6.4K | 11.5% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 3.8K | 10.3% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 67.7K | 7.9% |
| abpvn_hosts | blocklist | adguard | 1.0K | 36 | 3.5% |
| CJX Annoyance | blocklist | adguard | 1.8K | 53 | 2.9% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 37 | 2.5% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.4K | 15 | 1.0% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 69 | 0.9% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 111 | 0.7% |
| AdBlockID | blocklist | adguard | 3.8K | 10 | 0.3% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 9 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 32 | 0.2% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 7 | 0.1% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 1 | 0.1% |

</details>

---

### OISD Blocklist Big

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 213.6K | Targets: 66 | Unique: 0 | Conflicts: 22</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.6K | 99.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 63.7K | 98.9% |
| hufilter | blocklist | hostname | 92 | 81 | 88.0% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 298 | 84.7% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 388 | 82.9% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 530 | 78.5% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 12.3K | 76.9% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.4K | 66.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 81.8K | 61.1% |
| phishing_army | blocklist | domain | 146.9K | 68.1K | 46.4% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| YousList | blocklist | hostname | 625 | 266 | 42.6% |
| HaGeZi Pro | blocklist | domain | 234.8K | 92.2K | 39.3% |
| WaLLy3K | blocklist | domain | 351 | 134 | 38.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 46 | 36.8% |
| Adaway | blocklist | hostname | 6.5K | 2.4K | 36.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 104 | 35.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.4K | 34.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 64.5K | 32.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 8.3K | 27.9% |
| kadantiscam | blocklist | domain | 52.7K | 12.1K | 22.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 19.4K | 21.6% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 6.5K | 21.4% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 87 | 21.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 15.7K | 20.7% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 49.0K | 20.4% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 19 | 19.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.5K | 18.8% |
| Spam404 | blocklist | domain | 8.1K | 1.5K | 18.7% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 37.8K | 18.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 57 | 14.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 3.8K | 10.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 36 | 9.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.4K | 9.0% |
| tranco | allowlist | domain_top | 500 | 15 | 3.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 14 | 2.8% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 187 | 1.6% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1.7K | 1.6% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 82 | 1.3% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 2 | 1.3% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 295 | 1.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 38 | 1.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 38 | 1.0% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 7 | 1.0% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 15 | 1.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 111 | 0.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 113 | 0.7% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 376 | 0.6% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 440 | 0.6% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 2.3K | 0.5% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 1.3K | 0.4% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 19 | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 4.7K | 0.4% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 22 | 0.3% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 8 | 0.3% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 16 | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 3.1K | 0.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 15 | 0.3% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1.1K | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 9 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 32 | 0.2% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 45 | 0.2% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 256 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 45 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 4 | 0.0% |

</details>

---

### OISD Blocklist NSFW Small

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 16.6K | Targets: 37 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 5.3K | 8.7% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 5.8K | 7.6% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 11.3K | 5.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 24 | 1.7% |
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 2 | 0.3% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 21 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 51 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 55 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 7 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 8 | 0.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 216 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 16 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 76 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 21 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 111 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 217 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 113 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 111 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 31 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 17 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 20 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 4 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 17 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 6 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 25 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 9 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 7 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

</details>

---

### OISD Blocklist NSFW Small

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 16.6K | Targets: 10 | Unique: 16.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.4K | 24 | 1.7% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 2 | 0.2% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 55 | 0.2% |
| EasyList | blocklist | adguard | 66.4K | 67 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 111 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 76 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 113 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 111 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 12 | 0.0% |

</details>

---

### OISD Blocklist Small

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 64.4K | Targets: 62 | Unique: 0 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hufilter | blocklist | hostname | 92 | 83 | 90.2% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 525 | 77.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1.6K | 45.4% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 63.7K | 29.8% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 59.2K | 29.8% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 4.7K | 25.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 54.0K | 23.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 22 | 17.6% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 16 | 16.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 4.7K | 15.9% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 30.7K | 15.1% |
| YousList | blocklist | hostname | 625 | 94 | 15.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 4.0K | 13.1% |
| Adaway | blocklist | hostname | 6.5K | 745 | 11.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 25 | 7.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 908 | 6.0% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 24 | 5.9% |
| WaLLy3K | blocklist | domain | 351 | 20 | 5.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 22 | 5.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 13 | 4.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 576 | 4.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 5.5K | 4.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1.4K | 4.0% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 66 | 4.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 3.6K | 4.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.1K | 4.0% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 11 | 2.9% |
| tranco | allowlist | domain_top | 500 | 11 | 2.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 29 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 29 | 0.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 5 | 0.7% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 68 | 0.6% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 76 | 0.5% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 58 | 0.4% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 257 | 0.3% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 1.0K | 0.3% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 212 | 0.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 167 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 10 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 2 | 0.1% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 7 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 3 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 9 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 77 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 2 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 40 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 21 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 94 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 24 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 8 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 177 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 299 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |

</details>

---

### OISD Blocklist Small

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 64.4K | Targets: 24 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 849 | 63.9% |
| EasyList | blocklist | adguard | 66.4K | 37.2K | 55.9% |
| local_adg_blocklist | blocklist | adguard | 7 | 3 | 42.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 525 | 40.6% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 63.7K | 29.8% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 59.2K | 29.6% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 42 | 11.4% |
| Easy Privacy | blocklist | adguard | 56.1K | 2.7K | 4.8% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 5.5K | 4.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 1.4K | 4.0% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 66 | 4.0% |
| abpvn_hosts | blocklist | adguard | 1.0K | 29 | 2.8% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 59 | 2.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 28 | 1.9% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 76 | 0.5% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 25 | 0.3% |
| CJX Annoyance | blocklist | adguard | 1.8K | 4 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.4K | 2 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 5 | 0.1% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.4K | 2 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 73 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 8 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 146.5K | 2 | 0.0% |

</details>

---

### OpenPhish_Feed

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 290 | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 2 | 1.3% |
| phishing_army | blocklist | domain | 146.9K | 277 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 3 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 3 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1 | 0.0% |

</details>

---

### pexcn Torrent Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 82 | Targets: 6 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| CF_Torrent_Trackers | blocklist | domain_url | 117 | 82 | 70.1% |
| Torrent Trackers | blocklist | domain | 519 | 80 | 15.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |

</details>

---

### ph00lt0_blocklist

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 36.7K | Targets: 24 | Unique: 24.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_adg_blocklist | blocklist | adguard | 7 | 2 | 28.6% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.4K | 278 | 11.8% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 72 | 5.4% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 36 | 2.8% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 1.4K | 2.2% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 7 | 1.9% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 3.8K | 1.8% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 26 | 1.6% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 2.4K | 1.2% |
| EasyList | blocklist | adguard | 66.4K | 666 | 1.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 25 | 0.9% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 1.1K | 0.8% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 11 | 0.7% |
| Easy Privacy | blocklist | adguard | 56.1K | 344 | 0.6% |
| RPiList_specials-phishing | blocklist | adguard | 146.5K | 464 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 57 | 0.3% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 55 | 0.3% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 1.5K | 0.2% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.4K | 1 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 1 | 0.0% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 2 | 0.0% |

</details>

---

### ph00lt0_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 36.7K | Targets: 76 | Unique: 110 | Conflicts: 166</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 70 | 44.6% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 701 | 19.6% |
| tranco | allowlist | domain_top | 500 | 82 | 16.4% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 47 | 13.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 51 | 10.9% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 48 | 9.6% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.3K | 8.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.5K | 8.3% |
| Adaway | blocklist | hostname | 6.5K | 520 | 8.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 10 | 8.0% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 7 | 7.1% |
| YousList | blocklist | hostname | 625 | 42 | 6.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 2.0K | 6.6% |
| hufilter | blocklist | hostname | 92 | 6 | 6.5% |
| hkamran80_smarttv | blocklist | domain | 294 | 17 | 5.8% |
| WaLLy3K | blocklist | domain | 351 | 19 | 5.4% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 144 | 5.4% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 36 | 5.3% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 27 | 3.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 10 | 2.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 42 | 2.5% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 10 | 2.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.4K | 2.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1.4K | 2.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 279 | 2.1% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 2 | 2.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 4.6K | 2.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 522 | 2.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 287 | 1.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 3.8K | 1.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.4K | 1.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1.6K | 1.8% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 6 | 1.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 26 | 1.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 67 | 1.5% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 2.4K | 1.2% |
| OpenPhish_Feed | blocklist | domain_http_url | 290 | 3 | 1.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 58 | 1.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1.1K | 0.8% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 3 | 0.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 170 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 511 | 0.5% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 2.6K | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 17 | 0.4% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 17 | 0.4% |
| phishing_army | blocklist | domain | 146.9K | 458 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 57 | 0.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 55 | 0.3% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 10 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 2.0K | 0.2% |
| kadantiscam | blocklist | domain | 52.7K | 91 | 0.2% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 23 | 0.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 21 | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 288 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 7 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1.1K | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 3 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 1 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 95 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 5 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 78 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 9 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 124 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 76 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 3 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 60 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |

</details>

---

### phishing_army

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 146.9K | Targets: 36 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OpenPhish_Feed | blocklist | domain_http_url | 290 | 277 | 95.5% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 12.4K | 77.1% |
| kadantiscam | blocklist | domain | 52.7K | 23.7K | 44.9% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 56.3K | 42.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 68.1K | 31.9% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 75.2K | 31.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 18.2K | 20.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 20 | 4.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 7.3K | 3.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 157 | 2 | 1.3% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 458 | 1.2% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 969 | 0.9% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 27 | 0.6% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 18 | 0.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.1K | 0.2% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 1 | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 26 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 7 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 450 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 452 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 76 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 17 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 11 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 8 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 3 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |

</details>

---

### Public_DNS4

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 6.3K | Targets: 15 | Unique: 5.5K | Conflicts: 27</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_list | blocklist | ipv4 | 731 | 558 | 76.3% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 33 | 50.0% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 83 | 5.6% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 81 | 4.7% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 27 | 0.2% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 27 | 0.2% |
| Greensnow | blocklist | ipv4 | 1.9K | 1 | 0.1% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 1 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 3 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 3 | 0.0% |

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
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 145 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 46 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 47 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 296 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 67 | 0.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 299 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 298 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 241 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 4 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 25 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |

</details>

---

### quidsup_notrack-malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 125 | Targets: 26 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 9 | 0.3% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 49 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 13 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 46 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 7 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 5 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 27 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 74 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 14 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 22 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 10 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 7 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 12 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 28 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 29 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 18 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 20 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 35 | 0.0% |

</details>

---

### quidsup_notrack-tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.2K | Targets: 54 | Unique: 0 | Conflicts: 50</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 576 | 16.1% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| WaLLy3K | blocklist | domain | 351 | 35 | 10.0% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 33 | 8.1% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 8 | 8.1% |
| tranco | allowlist | domain_top | 500 | 37 | 7.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| Adaway | blocklist | hostname | 6.5K | 433 | 6.6% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.2K | 6.3% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1.3K | 3.5% |
| YousList | blocklist | hostname | 625 | 21 | 3.4% |
| hufilter | blocklist | hostname | 92 | 3 | 3.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 912 | 3.0% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 10 | 2.6% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 323 | 2.1% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 2 | 2.1% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 12 | 1.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.7K | 1.8% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 6 | 1.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 908 | 1.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 10 | 1.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 189 | 1.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1.2K | 1.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 991 | 1.3% |
| pexcn Torrent Trackers | blocklist | domain_url | 82 | 1 | 1.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 2.3K | 1.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 2.1K | 1.0% |
| CF_Torrent_Trackers | blocklist | domain_url | 117 | 1 | 0.9% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 26 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 26 | 0.7% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 1.4K | 0.6% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 159 | 0.5% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| Torrent Trackers | blocklist | domain | 519 | 2 | 0.4% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 4 | 0.2% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 585 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 10 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 133 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 6 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 25 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 5 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 25 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 22 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 7 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 30 | 0.0% |

</details>

---

### RedDragonWebDesign_block-everything

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 681 | Targets: 1 | Unique: 680 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EasyList | blocklist | adguard | 66.4K | 1 | 0.0% |

</details>

---

### RPiList_specials-malware

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 854.1K | Targets: 17 | Unique: 591.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.4K | 2.4K | 99.4% |
| RPiList_specials-phishing | blocklist | adguard | 146.5K | 125.9K | 86.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 64.9K | 48.4% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 67.7K | 31.7% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 1.5K | 4.2% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 8 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.4K | 3 | 0.2% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 2 | 0.2% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 1 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 225 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 12 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 73 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 16.3K | 14 | 0.1% |
| EasyList | blocklist | adguard | 66.4K | 42 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.1K | 3 | 0.0% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 1 | 0.0% |

</details>

---

### RPiList_specials-phishing

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 146.5K | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 55.8K | 41.7% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 67.1K | 31.4% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 125.9K | 14.7% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 464 | 1.3% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.4K | 3 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 11 | 0.0% |
| EasyList | blocklist | adguard | 66.4K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 2 | 0.0% |

</details>

---

### Rutgers_DROP

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.7K | Targets: 23 | Unique: 0 | Conflicts: 28</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 282 | 119 | 42.2% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 81 | 10.4% |
| Greensnow | blocklist | ipv4 | 1.9K | 133 | 7.1% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 909 | 6.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 37 | 5.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 35 | 4.1% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 1.2K | 3.5% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 270 | 2.9% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 407 | 2.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 405 | 2.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 659 | 1.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 29 | 1.1% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 1 | 0.7% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 81 | 0.7% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 18 | 0.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 2 | 0.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 27 | 0.2% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 28 | 0.2% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 28 | 0.2% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 55 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 11 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 3 | 0.0% |

</details>

---

### ScriptzTeam_BadIPS

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.6K | Targets: 17 | Unique: 2.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 282 | 61 | 21.6% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 15 | 1.9% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 29 | 1.7% |
| Greensnow | blocklist | ipv4 | 1.9K | 18 | 1.0% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 88 | 0.6% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 117 | 0.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 139 | 0.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 1 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 19 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 3 | 0.1% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 10 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 17 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 4 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 7 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 8 | 0.0% |

</details>

---

### Sefinek_Known_Bots_IP

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 11.5K | Targets: 23 | Unique: 0 | Conflicts: 11.5K</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 11.5K | 100.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 11.5K | 100.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 16 | 24.2% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 524 | 3.6% |
| DoH_IP_list | blocklist | ipv4 | 731 | 22 | 3.0% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 32 | 2.2% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 32 | 1.9% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 28 | 1.6% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 90 | 0.6% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 103 | 0.6% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 27 | 0.4% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 50 | 0.4% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 3 | 0.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 25 | 0.3% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 2 | 0.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 2 | 0.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 42 | 0.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 15 | 0.1% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 34 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 4 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 9 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 8 | 0.0% |

</details>

---

### Sentinel_Greylist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 9.3K | Targets: 26 | Unique: 0 | Conflicts: 25</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 215 | 25.0% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 55 | 19.5% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 826 | 16.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 270 | 15.6% |
| Greensnow | blocklist | ipv4 | 1.9K | 262 | 14.0% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 1.8K | 12.7% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 3.6K | 10.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 1.3K | 8.8% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 49 | 7.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 1.4K | 7.8% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 1.7K | 7.5% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1.1K | 7.4% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 4.2K | 7.2% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 50 | 6.4% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 738 | 6.1% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 45 | 4.7% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 14 | 1.5% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 153 | 0.9% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 4 | 0.8% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 67 | 0.4% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 4 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 25 | 0.2% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 25 | 0.2% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 32 | 0.0% |

</details>

---

### ShadowWhisperer's Dating List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.4K | Targets: 8 | Unique: 1.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist NSFW Small | blocklist | adguard | 16.6K | 24 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 10 | 0.0% |
| EasyList | blocklist | adguard | 66.4K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 15 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 1 | 0.0% |

</details>

---

### ShadowWhisperer's Dating List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.4K | Targets: 18 | Unique: 1.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Social | blocklist | hostname | 3.8K | 12 | 0.3% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 12 | 0.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 24 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 15 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 3 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 10 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 19 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 30 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 14 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 16 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 11 | 0.0% |

</details>

---

### ShadowWhisperer_Allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 719 | Targets: 38 | Unique: 381 | Conflicts: 265</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_windows | allowlist | domain | 9 | 1 | 11.1% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 1 | 5.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 56 | 3.3% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| tranco | allowlist | domain_top | 500 | 10 | 2.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 7 | 1.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 6 | 1.4% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 2 | 1.1% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 3 | 1.0% |
| WaLLy3K | blocklist | domain | 351 | 3 | 0.9% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 20 | 0.5% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 20 | 0.5% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 2 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 11 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 27 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 14 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 10 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 27 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 16 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 31 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 7 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 6 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Ads

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 30.3K | Targets: 53 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 488 | 29.9% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 977 | 27.3% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 146 | 21.6% |
| WaLLy3K | blocklist | domain | 351 | 54 | 15.4% |
| YousList | blocklist | hostname | 625 | 87 | 13.9% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 46 | 13.1% |
| hufilter | blocklist | hostname | 92 | 11 | 12.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2.0K | 10.6% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 31 | 8.1% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 7 | 7.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 20 | 6.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 26 | 6.4% |
| Adaway | blocklist | hostname | 6.5K | 409 | 6.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 4.0K | 6.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 912 | 6.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 7 | 5.6% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 2.0K | 5.4% |
| tranco | allowlist | domain_top | 500 | 19 | 3.8% |
| HaGeZi Pro | blocklist | domain | 234.8K | 8.6K | 3.7% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 7.2K | 3.5% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 6.8K | 3.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 6.5K | 3.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 364 | 2.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.8K | 2.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 2.0K | 2.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 4 | 1.0% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 3 | 0.7% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 15 | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 15 | 0.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 51 | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 234 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 172 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 133 | 0.2% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 206 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 13 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 20 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 69 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 5 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 12 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 7 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 18 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 12 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 292 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Adult

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 216.3K | Targets: 32 | Unique: 163.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 11.3K | 68.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 18.3K | 29.9% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 20.3K | 26.5% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 2 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 76 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 496 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 286 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 450 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 197 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 77 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 15 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 51 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 256 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 70 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 103 | 0.1% |
| phishing_army | blocklist | domain | 146.9K | 3 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 178 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 177 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 18 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 28 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 5 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 3 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 24 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 98 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 4 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 9 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 29.6K | Targets: 43 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 49 | 39.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 4.7K | 7.3% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 46 | 6.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 8.9K | 6.6% |
| HaGeZi Pro | blocklist | domain | 234.8K | 10.3K | 4.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 8.3K | 3.9% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 604 | 3.2% |
| YousList | blocklist | hostname | 625 | 16 | 2.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.7K | 2.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 4.5K | 2.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 53 | 1.5% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 4 | 1.1% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 159 | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 73 | 0.6% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 170 | 0.5% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| Spam404 | blocklist | domain | 8.1K | 31 | 0.4% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 35 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 259 | 0.3% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 169 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 132 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 14 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 530 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 15 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 629 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 21 | 0.1% |
| kadantiscam | blocklist | domain | 52.7K | 60 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.6K | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 36 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 41 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 11 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 3 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 6 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 2 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 21 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 119 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 8 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Scam

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.2K | Targets: 28 | Unique: 4.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 897 | 1.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 25 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 14 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 153 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 142 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 21 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 692 | 0.1% |
| kadantiscam | blocklist | domain | 52.7K | 12 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 82 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 14 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 6 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 91 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 10 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 7 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 10 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 4 | 0.0% |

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
| ph00lt0_blocklist | blocklist | domain | 36.7K | 58 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 16 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 100 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 16 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 18 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 5 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 9 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 118 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 7 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 92 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 9 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 9 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 26 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |

</details>

---

### Sinfonietta_Adult

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 61.2K | Targets: 43 | Unique: 0 | Conflicts: 3</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Porn | blocklist | hostname | 76.8K | 61.2K | 79.6% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 5.3K | 32.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 18.3K | 8.5% |
| pexcn Torrent Trackers | blocklist | domain_url | 82 | 2 | 2.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 64 | 1.8% |
| YousList | blocklist | hostname | 625 | 11 | 1.8% |
| Torrent Trackers | blocklist | domain | 519 | 9 | 1.7% |
| CF_Torrent_Trackers | blocklist | domain_url | 117 | 2 | 1.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 876 | 1.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 14 | 1.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 122 | 0.9% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 141 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 615 | 0.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 133 | 0.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 212 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 563 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 78 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 13 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 376 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 492 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 14 | 0.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 1 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 22 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 9 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 36 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 128 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 274 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 19 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 37 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 11 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 7 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 47 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 13 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 17 | 0.0% |

</details>

---

### Sinfonietta_Gambling

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 2.7K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 2.7K | 3.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 144 | 0.4% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1.2K | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 24 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 8 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 2 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 18 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2 | 0.0% |

</details>

---

### Sinfonietta_Social

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.8K | Targets: 34 | Unique: 0 | Conflicts: 92</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Social | blocklist | hostname | 3.8K | 3.8K | 100.0% |
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| tranco | allowlist | domain_top | 500 | 28 | 5.6% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 20 | 2.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 30 | 1.8% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 12 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 14 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 26 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 42 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 32 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 35 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 77 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 17 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 15 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 38 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 29 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 61 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |

</details>

---

### Spam404

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 8.1K | Targets: 30 | Unique: 5.2K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 1.5K | 0.7% |
| HaGeZi Pro | blocklist | domain | 234.8K | 904 | 0.4% |
| WaLLy3K | blocklist | domain | 351 | 1 | 0.3% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 14 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 20 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 117 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 31 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 52 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 18 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 4 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 11 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 17 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 110 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 16 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 5 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 22 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 7 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 56 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 21 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |

</details>

---

### spamhaus_drop

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 1.8K | Targets: 2 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | cidr_ipv4 | 1.8K | 1.8K | 98.8% |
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
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1.1K | 0.8% |
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 2 | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 5.0K | 0.4% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5.0K | 0.4% |
| HaGeZi Pro | blocklist | domain | 234.8K | 284 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 134 | 0.1% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 115 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 20 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 6 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 5 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 45 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 17 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 17 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 4 | 0.0% |

</details>

---

### StevenBlack_Fake_Gambling

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 89.9K | Targets: 67 | Unique: 0 | Conflicts: 76</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2.7K | 100.0% |
| Adaway | blocklist | hostname | 6.5K | 6.5K | 99.7% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3.6K | 99.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 13.0K | 99.3% |
| local_domain_blocklist | blocklist | domain | 7 | 6 | 85.7% |
| kadantiscam | blocklist | domain | 52.7K | 37.0K | 70.1% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 145 | 41.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 7.6K | 41.0% |
| YousList | blocklist | hostname | 625 | 241 | 38.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 20.7K | 27.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 400 | 24.5% |
| WaLLy3K | blocklist | domain | 351 | 84 | 23.9% |
| hkamran80_smarttv | blocklist | domain | 294 | 53 | 18.0% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 70 | 17.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 20 | 16.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 897 | 14.5% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| phishing_army | blocklist | domain | 146.9K | 18.2K | 12.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 46 | 12.1% |
| hufilter | blocklist | hostname | 92 | 11 | 12.0% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 9 | 9.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 19.4K | 9.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 12.0K | 9.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.2K | 8.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 13.2K | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 2.0K | 6.5% |
| tranco | allowlist | domain_top | 500 | 32 | 6.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3.6K | 5.6% |
| HaGeZi Pro | blocklist | domain | 234.8K | 12.8K | 5.5% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 33 | 4.9% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1.6K | 4.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 31 | 4.3% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 16 | 3.9% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 5.0K | 2.5% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 352 | 2.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 615 | 1.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 259 | 0.9% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 703 | 0.9% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 32 | 0.8% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 125 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 32 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 11 | 0.7% |
| Spam404 | blocklist | domain | 8.1K | 52 | 0.6% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 3.8K | 0.5% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1.3K | 0.5% |
| OpenPhish_Feed | blocklist | domain_http_url | 290 | 1 | 0.3% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 15 | 0.3% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 809 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 40 | 0.3% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 251 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 31 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 14 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 3 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 7 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1.1K | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1.3K | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 20 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 74 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 103 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 4 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 6 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 175 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 9 | 0.0% |

</details>

---

### StevenBlack_Porn

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 76.8K | Targets: 46 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 61.2K | 100.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 5.8K | 35.3% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 20.3K | 9.4% |
| pexcn Torrent Trackers | blocklist | domain_url | 82 | 2 | 2.4% |
| hufilter | blocklist | hostname | 92 | 2 | 2.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 72 | 2.0% |
| YousList | blocklist | hostname | 625 | 12 | 1.9% |
| Torrent Trackers | blocklist | domain | 519 | 9 | 1.7% |
| CF_Torrent_Trackers | blocklist | domain_url | 117 | 2 | 1.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 958 | 1.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 16 | 1.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 133 | 1.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 157 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 703 | 0.8% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 172 | 0.6% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 257 | 0.4% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 95 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 669 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 342 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 25 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 440 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 14 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 585 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 16 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 159 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 9 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 41 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 1 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 43 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 14 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 40 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 9 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 1 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 50 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 21 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 13 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |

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
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 12 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 14 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 42 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 26 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 35 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 38 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 17 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 15 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 77 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 61 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 29 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 32 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |

</details>

---

### ThreatFox_Hostfile

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 25.5K | Targets: 27 | Unique: 14.2K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 468 | 86 | 18.4% |
| quidsup_notrack-malware | blocklist | domain | 125 | 2 | 1.6% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1.7K | 1.6% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 522 | 1.4% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 4 | 0.6% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 5.3K | 0.4% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 14 | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 338 | 0.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 573 | 0.2% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2.1K | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 22 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 295 | 0.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 142 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 139 | 0.1% |
| kadantiscam | blocklist | domain | 52.7K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 26 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 6 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 6 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 9 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 26 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 3 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |

</details>

---

### ThreatView_Domain_High-Confidence

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 157 | Targets: 11 | Unique: 12 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OpenPhish_Feed | blocklist | domain_http_url | 290 | 2 | 0.7% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 70 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 5 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 59 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 2 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 2 | 0.0% |

</details>

---

### ThreatView_IP_HighConfidence

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 14.7K | Targets: 26 | Unique: 0 | Conflicts: 90</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Brute | blocklist | ipv4 | 963 | 573 | 59.5% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 7.2K | 49.8% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 5.9K | 39.4% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 3.4K | 27.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 407 | 23.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 1.3K | 14.0% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 82 | 10.5% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 3.5K | 10.1% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 84 | 9.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 1.6K | 8.8% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 2.0K | 8.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 55 | 8.7% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 24 | 8.5% |
| Greensnow | blocklist | ipv4 | 1.9K | 158 | 8.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 3.9K | 6.8% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 324 | 6.3% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 8 | 6.0% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 25 | 2.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 90 | 0.8% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 90 | 0.8% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 8 | 0.8% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 19 | 0.7% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 42 | 0.2% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 30 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 30 | 0.0% |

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
<summary>List Type: blocklist | Source Type: domain | Total: 519 | Targets: 10 | Unique: 302 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| pexcn Torrent Trackers | blocklist | domain_url | 82 | 80 | 97.6% |
| CF_Torrent_Trackers | blocklist | domain_url | 117 | 112 | 95.7% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 9 | 0.0% |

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
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 10 | 1.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 6 | 1.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 4 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 6 | 1.2% |
| WaLLy3K | blocklist | domain | 351 | 4 | 1.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 30 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 28 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 28 | 0.7% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| YousList | blocklist | hostname | 625 | 2 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 19 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 82 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 36 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 37 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 3 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.2K | 1 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 19 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 1 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 6 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 10 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 15 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 33 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 7 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 4 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 34 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 31 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 11 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 27 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 3 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 32 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |

</details>

---

### Ukrainian Ad Filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.5K | Targets: 8 | Unique: 1.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EasyList | blocklist | adguard | 66.4K | 49 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 11 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 854.1K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 30 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.1K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 37 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 28 | 0.0% |

</details>

---

### Ukrainian Privacy Filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 368 | Targets: 11 | Unique: 26 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 5 | 0.4% |
| Easy Privacy | blocklist | adguard | 56.1K | 164 | 0.3% |
| Easy Privacy | allowlist | adguard | 862 | 1 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 42 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 53 | 0.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 65 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 7 | 0.0% |
| EasyList | blocklist | adguard | 66.4K | 2 | 0.0% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 1 | 0.0% |

</details>

---

### URLHaus (Abuse.ch)

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 468 | Targets: 13 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 86 | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 365 | 0.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 388 | 0.2% |
| HaGeZi Pro | blocklist | domain | 234.8K | 121 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 51 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 213 | 0.1% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 42 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 24 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 43 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 8 | 0.0% |

</details>

---

### URLHaus_Text

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 188.6K | Targets: 1 | Unique: 188.5K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | adguard_http_url | 101 | 2 | 2.0% |

</details>

---

### URLHaus_Text

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 17.4K | Targets: 24 | Unique: 8.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 8.0K | 23.3% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 153 | 1.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 5 | 0.8% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 5 | 0.6% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 104 | 0.6% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 267 | 0.5% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 1 | 0.4% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 21 | 0.4% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 4 | 0.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 3 | 0.3% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 54 | 0.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 3 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 30 | 0.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 2 | 0.2% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 23 | 0.2% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 42 | 0.2% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 7 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 16 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 257 | 0.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 22 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 1 | 0.0% |

</details>

---

### USOM-Blocklists-ips

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 17.1K | Targets: 35 | Unique: 9.6K | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 5 | 10.9% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 284 | 5.5% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 47 | 4.0% |
| BlockListDE_Strong | blocklist | ipv4 | 282 | 9 | 3.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 5.7K | 2.6% |
| Firehol_GPF_Comics | blocklist | ipv4 | 957 | 18 | 1.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 860 | 9 | 1.0% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 299 | 0.9% |
| Greensnow | blocklist | ipv4 | 1.9K | 15 | 0.8% |
| BlockListDE_Brute | blocklist | ipv4 | 963 | 7 | 0.7% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 424 | 0.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 9.3K | 67 | 0.7% |
| Firehol_Botscout_1d | blocklist | ipv4 | 134 | 1 | 0.7% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 104 | 0.6% |
| Rutgers_DROP | blocklist | ipv4 | 1.7K | 11 | 0.6% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 335 | 2 | 0.6% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 31 | 0.6% |
| BruteforceBlocker | blocklist | ipv4_find | 778 | 5 | 0.6% |
| Firehol_level2 | blocklist | ipv4 | 14.4K | 66 | 0.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 111 | 0.5% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 49 | 0.4% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 57 | 0.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 42 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 44 | 0.3% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 8 | 0.3% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 3 | 0.2% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 3 | 0.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 630 | 1 | 0.2% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.5K | 4 | 0.2% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.7K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 4 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 4 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.3K | 3 | 0.0% |

</details>

---

### Viriback_Dump

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 5.0K | Targets: 17 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2.4K | 13.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2.1K | 0.9% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 4.0K | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 3.9K | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 204 | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 14 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 77 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 166 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 11 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 101 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 15 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |

</details>

---

### Viriback_Dump

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.1K | Targets: 12 | Unique: 367 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 3 | 6.5% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 4.4K | 2.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 284 | 1.7% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 7 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.0K | 3 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 13 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 14.7K | 1 | 0.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 2 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 12.2K | 3 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 22.6K | 4 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 7 | 0.0% |

</details>

---

### VXVault_URLList

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 101 | Targets: 1 | Unique: 99 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus_Text | blocklist | adguard_http_url | 188.6K | 2 | 0.0% |

</details>

---

### VXVault_URLList

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 46 | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 12.2K | 46 | 0.4% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 3 | 0.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.2K | 1 | 0.1% |
| HaGeZi_TIF | blocklist | ipv4 | 34.4K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 23 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 17.4K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 5 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 57.7K | 1 | 0.0% |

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
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| Adaway | blocklist | hostname | 6.5K | 54 | 0.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 2 | 0.7% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 18 | 0.5% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 83 | 0.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 3 | 0.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 1 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 54 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 35 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 20 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 19 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 171 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 84 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 81 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 134 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 12 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 7 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 234.8K | 77 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 20 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 3 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 36 | 0.0% |

</details>

---

### Warui_Adhosts

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 75.8K | Targets: 64 | Unique: 0 | Conflicts: 90</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Adaway | blocklist | hostname | 6.5K | 6.4K | 97.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.6K | 73.1% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| YousList | blocklist | hostname | 625 | 231 | 37.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.2K | 33.6% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 2 | 28.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3.6K | 27.7% |
| WaLLy3K | blocklist | domain | 351 | 81 | 23.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 20.7K | 23.0% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 67 | 19.0% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 60 | 15.7% |
| hkamran80_smarttv | blocklist | domain | 294 | 45 | 15.3% |
| hufilter | blocklist | hostname | 92 | 14 | 15.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 187 | 11.5% |
| quidsup_notrack-malware | blocklist | domain | 125 | 14 | 11.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 44 | 10.8% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 9 | 9.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 15.7K | 7.3% |
| tranco | allowlist | domain_top | 500 | 34 | 6.8% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 991 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 1.8K | 5.9% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 10.8K | 5.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 3.1K | 4.7% |
| HaGeZi Pro | blocklist | domain | 234.8K | 9.9K | 4.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 27 | 3.8% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 1.4K | 3.8% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 25 | 3.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 8 | 1.9% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 3.2K | 1.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 25 | 1.5% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 876 | 1.4% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 958 | 1.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 41 | 1.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 41 | 1.1% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 134 | 0.9% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 609 | 0.5% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 132 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| Spam404 | blocklist | domain | 8.1K | 21 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 2.5K | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 7 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 17 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.4K | 2 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 20 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 360 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 980 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 75 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 51 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 2 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 9 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 33 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 62 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 15 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 25 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 41 | 0.0% |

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
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 198 | 1.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 108 | 0.8% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 3 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 26 | 0.7% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 231 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 87 | 0.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 241 | 0.3% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 2 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 419 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 150 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 266 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 16 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 42 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 94 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 21 | 0.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 192 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 7 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 5 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 5 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 21 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 3 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 12 | 0.0% |

</details>

---

### YousList-AdGuard

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 7.4K | Targets: 8 | Unique: 7.2K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| OISD Blocklist Big | blocklist | adguard | 213.6K | 69 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 64.4K | 25 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 36.7K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 199.8K | 39 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.1K | 10 | 0.0% |
| EasyList | blocklist | adguard | 66.4K | 11 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 133.9K | 4 | 0.0% |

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
| YousList | blocklist | hostname | 625 | 5 | 0.8% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| Adaway | blocklist | hostname | 6.5K | 28 | 0.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 50 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 52 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 2 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 4 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 75 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 74 | 0.1% |
| HaGeZi Pro | blocklist | domain | 234.8K | 41 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 39 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 9 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 7 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 9 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 45 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 8 | 0.0% |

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
| Adaway | blocklist | hostname | 6.5K | 268 | 4.1% |
| HaGeZi Apple Tracker | blocklist | domain | 99 | 4 | 4.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 89.9K | 3.6K | 4.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 576 | 3.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2.6K | 3.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 30.3K | 977 | 3.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 424 | 3.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 406 | 11 | 2.7% |
| OISD Blocklist Small | blocklist | domain_adguard | 64.4K | 1.6K | 2.5% |
| AdGuard Base filter | blocklist | domain_adguard | 675 | 13 | 1.9% |
| ph00lt0_blocklist | blocklist | domain | 36.7K | 701 | 1.9% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 719 | 11 | 1.5% |
| HaGeZi Pro | blocklist | domain | 234.8K | 3.0K | 1.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.4K | 1.2% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 412 | 5 | 1.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 213.6K | 2.4K | 1.1% |
| HaGeZi Amazon Tracker | blocklist | domain | 381 | 4 | 1.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 199.1K | 1.6K | 0.8% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 3 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 14 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 14 | 0.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 29.6K | 53 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 64 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 72 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 17 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 133.9K | 72 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 696.4K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.5K | 1 | 0.0% |
| phishing_army | blocklist | domain | 146.9K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 365.8K | 8 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 103.2K | 6 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 293.9K | 30 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 8 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 52.7K | 9 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 26 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 216.3K | 5 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 16.0K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.3M | 15 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 16.3K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 16.6K | 7 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |

</details>

---

### Yoyo AdServers-IPList

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 8.7K | Targets: 4 | Unique: 8.6K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 1 | 0.1% |
| HaGeZi_DoH | blocklist | ipv4 | 1.5K | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 219.8K | 46 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 17.1K | 1 | 0.0% |

</details>

---

## About

This overlap analysis is automatically generated by the [DNS Toolkit](https://github.com/phani-kb/dns-toolkit) to help understand relationships between different DNS sources.

**Note:** Per-source percentages are computed as (overlap_count / source_total_count) × 100. In `Overlap with Other Sources` table the displayed Overlap % is computed relative to the target (overlap_count / target_total_count) × 100.

