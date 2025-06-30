# DNS Toolkit - Detailed Overlap Analysis

This document provides comprehensive overlap analysis between different DNS sources, showing how entries are shared across blocklists and allowlists.

**Last Updated:** 2027-01-02 16:51:38 UTC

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
| Total Entries Analyzed | 9.9M |

**Sources by List Type:**

| List Type | Count |
|-----------|-------|
| allowlist | 22 |
| blocklist | 141 |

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
<summary>List Type: blocklist | Source Type: domain | Total: 203.0K | Targets: 71 | Unique: 0 | Conflicts: 52</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Adaway | blocklist | hostname | 6.5K | 4.9K | 74.6% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 241 | 68.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.4K | 67.7% |
| YousList | blocklist | hostname | 625 | 419 | 67.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 11.2K | 62.5% |
| WaLLy3K | blocklist | domain | 350 | 171 | 48.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 165 | 44.4% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 315 | 44.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 29.3K | 41.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 583 | 36.0% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 34 | 35.1% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 138 | 34.6% |
| hufilter | blocklist | hostname | 92 | 31 | 33.7% |
| hkamran80_smarttv | blocklist | domain | 294 | 96 | 32.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 110 | 29.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 8.1K | 25.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 3.7K | 24.3% |
| quidsup_notrack-malware | blocklist | domain | 125 | 29 | 23.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 49.6K | 20.7% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.6K | 20.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 36.7K | 17.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 35.9K | 16.9% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2.5K | 16.7% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 10.8K | 14.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 13.2K | 13.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.6K | 13.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 4.4K | 11.6% |
| tranco | allowlist | domain_top | 500 | 34 | 6.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 3.6K | 2.8% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 142 | 2.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 16 | 2.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 77 | 2.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 77 | 2.0% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 20 | 1.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 219 | 1.2% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 3.3K | 1.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 563 | 0.9% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 669 | 0.9% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 26 | 0.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 3 | 0.7% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 18 | 0.7% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 67 | 0.6% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 1 | 0.5% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 2 | 0.4% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 116 | 0.4% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 463 | 0.4% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 157 | 0.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 49 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 21 | 0.3% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 3 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 723 | 0.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 459 | 0.2% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 11 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 34 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 16 | 0.2% |
| kadantiscam | blocklist | domain | 49.2K | 83 | 0.2% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 5 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 581 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.1K | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 743 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 211 | 0.1% |
| phishing_army | blocklist | domain | 146.2K | 63 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 3 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 39 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 111 | 0.0% |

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
| OISD Blocklist Big | blocklist | adguard | 212.8K | 30 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 23 | 0.0% |
| EasyList | blocklist | adguard | 73.9K | 3 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.5K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 22 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 1 | 0.0% |

</details>

---

### Adaway

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.5K | Targets: 49 | Unique: 0 | Conflicts: 35</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| YousList | blocklist | hostname | 625 | 111 | 17.8% |
| WaLLy3K | blocklist | domain | 350 | 54 | 15.4% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 2.7K | 15.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 6.4K | 8.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 269 | 7.5% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 6.5K | 6.8% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 6 | 6.2% |
| hufilter | blocklist | hostname | 92 | 5 | 5.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 17 | 4.6% |
| tranco | allowlist | domain_top | 500 | 19 | 3.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 408 | 3.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 433 | 2.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 10 | 2.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.9K | 2.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 11 | 1.5% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 520 | 1.4% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 10 | 1.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 409 | 1.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 4 | 1.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 685 | 1.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 2.1K | 1.0% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 3 | 0.8% |
| HaGeZi Pro | blocklist | domain | 240.0K | 1.8K | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 25 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 25 | 0.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 89 | 0.6% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1.0K | 0.5% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 5 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 14 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 28 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 28 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 14 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 16 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 24 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 50 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 4 | 0.0% |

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
| AdGuard DNS filter | blocklist | adguard | 213.8K | 35 | 0.0% |
| EasyList | blocklist | adguard | 73.9K | 5 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.5K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 4 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 9 | 0.0% |

</details>

---

### AdGuard Base filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.3K | Targets: 14 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 70.9K | 528 | 0.7% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 707 | 0.3% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 528 | 0.2% |
| EasyList | blocklist | adguard | 73.9K | 142 | 0.2% |
| AdBlockID | blocklist | adguard | 3.8K | 3 | 0.1% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 9 | 0.1% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 1 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 35 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.5K | 45 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 8 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 45 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 1 | 0.0% |

</details>

---

### AdGuard Base filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 712 | Targets: 28 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 528 | 0.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 161 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 13 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 58 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 688 | 0.3% |
| YousList | blocklist | hostname | 625 | 2 | 0.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 41 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 315 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 528 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 10 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 558 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 10 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 12 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 35 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 45 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 4 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 33 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 7 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 5 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |

</details>

---

### AdGuard CNAME Mail Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 41.0K | Targets: 9 | Unique: 40.8K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 157 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 9 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 4 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1 | 0.0% |

</details>

---

### AdGuard CNAME Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 307.3K | Targets: 22 | Unique: 183.4K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 108.2K | 50.8% |
| hufilter | blocklist | hostname | 92 | 16 | 17.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2.3K | 15.5% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 583 | 3.8% |
| HaGeZi Pro | blocklist | domain | 240.0K | 5.3K | 2.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 1.2K | 1.7% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.3K | 1.6% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 809 | 0.9% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 28 | 0.8% |
| Adaway | blocklist | hostname | 6.5K | 50 | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 1.4K | 0.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 206 | 0.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 79 | 0.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 358 | 0.5% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 2 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 42 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 60 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 4 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |

</details>

---

### AdGuard DNS filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 213.8K | Targets: 25 | Unique: 0 | Conflicts: 205</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardSDNSFilter_exceptions | allowlist | adguard | 208 | 204 | 98.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 92.0% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 64.4K | 90.8% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 1.2K | 86.9% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 74.0% |
| EasyList | blocklist | adguard | 73.9K | 54.2K | 73.2% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 707 | 52.8% |
| Easy Privacy | blocklist | adguard | 56.5K | 28.9K | 51.1% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 69.6K | 32.7% |
| local_adg_blocklist | blocklist | adguard | 7 | 2 | 28.6% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 53 | 14.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 2.4K | 6.3% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 4.6K | 3.6% |
| abpvn_hosts | blocklist | adguard | 1.0K | 23 | 2.2% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 30 | 2.0% |
| AdBlockID | allowlist | adguard | 92 | 1 | 1.1% |
| AdBlockID | blocklist | adguard | 3.8K | 35 | 0.9% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 10 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 115 | 0.6% |
| CJX Annoyance | blocklist | adguard | 1.8K | 9 | 0.5% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 39 | 0.5% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 10 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 2 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 234 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 145.8K | 12 | 0.0% |

</details>

---

### AdGuard DNS filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 213.0K | Targets: 68 | Unique: 0 | Conflicts: 38</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | domain_adguard | 712 | 688 | 96.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.5K | 92.7% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 64.4K | 90.8% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 296 | 84.1% |
| hufilter | blocklist | hostname | 92 | 70 | 76.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1.6K | 45.2% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| HaGeZi Pro | blocklist | domain | 240.0K | 87.3K | 36.4% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 108.2K | 35.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 69.6K | 32.7% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 4.9K | 27.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 8.1K | 25.3% |
| YousList | blocklist | hostname | 625 | 152 | 24.3% |
| quidsup_notrack-malware | blocklist | domain | 125 | 28 | 22.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 36.7K | 18.1% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 17 | 17.5% |
| Adaway | blocklist | hostname | 6.5K | 1.0K | 15.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2.1K | 13.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1.8K | 11.8% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.2K | 11.8% |
| WaLLy3K | blocklist | domain | 350 | 36 | 10.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 25 | 6.7% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2.4K | 6.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 21 | 5.6% |
| tranco | allowlist | domain_top | 500 | 26 | 5.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 5.0K | 5.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 20 | 5.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.2K | 4.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 552 | 4.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 4.6K | 3.6% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 10 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 36 | 0.9% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 36 | 0.9% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 10 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 115 | 0.6% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 45 | 0.4% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 339 | 0.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 272 | 0.4% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 11 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 10 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 183 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 261 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 29 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 7 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 10 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 203 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 2 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 4 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 12 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 7 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 542 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 19 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 258 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 3 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 3 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 103 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 327 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 8 | 0.0% |

</details>

---

### AdGuard Spyware Filter - Mobile

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.3K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 5 | 1.4% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 802 | 1.1% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 1.2K | 0.5% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 798 | 0.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 72 | 0.2% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.5K | 79 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 3 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 2 | 0.0% |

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
| Sinfonietta_Social | blocklist | hostname | 3.8K | 5 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 5 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_banks

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 4.0K | Targets: 10 | Unique: 4.0K | Conflicts: 23</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 3 | 1.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 9 | 0.5% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 10 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_firefox

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 18 | Targets: 3 | Unique: 14 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_issues

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 67 | Targets: 6 | Unique: 58 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_mac

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 11 | Targets: 2 | Unique: 6 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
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
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 3 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 11 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1 | 0.0% |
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
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |

</details>

---

### AntiAdBlockFilters

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 2.8K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 91.3% |
| Easy Privacy | blocklist | adguard | 56.5K | 2.0K | 3.6% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 2.0K | 1.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 2.0K | 0.9% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 25 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 58 | 0.1% |
| EasyList | blocklist | adguard | 73.9K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 2 | 0.0% |

</details>

---

### bigdargon_hostsVN

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 17.9K | Targets: 56 | Unique: 0 | Conflicts: 49</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.0K | 56.2% |
| Adaway | blocklist | hostname | 6.5K | 2.7K | 41.5% |
| YousList | blocklist | hostname | 625 | 197 | 31.5% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 90 | 24.2% |
| WaLLy3K | blocklist | domain | 350 | 83 | 23.7% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 75 | 21.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 203 | 12.5% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 12 | 12.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 30 | 10.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 12 | 9.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 6.2K | 8.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1.1K | 8.1% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 58 | 8.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 7.6K | 8.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.2K | 7.7% |
| tranco | allowlist | domain_top | 500 | 35 | 7.0% |
| hufilter | blocklist | hostname | 92 | 6 | 6.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 4.5K | 6.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2.0K | 6.3% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 21 | 5.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 11.2K | 5.5% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 21 | 5.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1.5K | 4.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 6.9K | 2.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 6.2K | 2.9% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 4.9K | 2.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 509 | 1.9% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 14 | 1.9% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 42 | 1.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 42 | 1.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 54 | 0.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 487 | 0.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 140 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 156 | 0.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 8 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 52 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 18 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 4 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 1 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 22 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 10 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 114 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 14 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 17 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 42 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 12 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 94 | 0.0% |

</details>

---

### BinaryDefense_Banlist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 382 | Targets: 19 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 314 | 10 | 3.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 116 | 0.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 11 | 0.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 50 | 0.5% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 217 | 0.5% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 66 | 0.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 87 | 0.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 47 | 0.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 4 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 170 | 0.2% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 9 | 0.2% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 4 | 0.2% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 26 | 0.2% |
| Greensnow | blocklist | ipv4 | 2.0K | 4 | 0.2% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 13 | 0.1% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 3 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 4 | 0.0% |

</details>

---

### BlockListDE_Brute

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 899 | Targets: 22 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Greensnow | blocklist | ipv4 | 2.0K | 101 | 5.2% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 728 | 4.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 290 | 1.9% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 72 | 0.7% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 1 | 0.6% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 4 | 0.4% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 5 | 0.4% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 1 | 0.3% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 136 | 0.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 205 | 0.2% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 33 | 0.2% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 2 | 0.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 19 | 0.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 2 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 22 | 0.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 2 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 13 | 0.1% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 12 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 2 | 0.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 8 | 0.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |

</details>

---

### BlockListDE_Strong

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 314 | Targets: 18 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 97 | 6.0% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 100 | 5.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 99 | 5.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 10 | 2.6% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 61 | 2.4% |
| Greensnow | blocklist | ipv4 | 2.0K | 45 | 2.3% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 231 | 1.4% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 97 | 0.7% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 213 | 0.5% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 54 | 0.5% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 28 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 259 | 0.2% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 14 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 10 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 3 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 9 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 11 | 0.0% |

</details>

---

### Blocklists UT1 Cryptojacking

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 11.5K | Targets: 38 | Unique: 10.0K | Conflicts: 5</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 3 | 2.4% |
| WaLLy3K | blocklist | domain | 350 | 4 | 1.1% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 24 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 74 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 21 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 204 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 4 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 204 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 148 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 33 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 127 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 3 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 2 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 17 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 49 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 34 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 36 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 67 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 17 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 8 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 40 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 4 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 265 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 45 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 4 | 0.0% |

</details>

---

### Blocklists UT1 Malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 240.0K | Targets: 48 | Unique: 22.8K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17.6K | 97.2% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 2.1K | 42.5% |
| phishing_army | blocklist | domain | 146.2K | 60.8K | 41.6% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 211 | 40.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 31.8K | 24.5% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 38.9K | 18.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 992 | 7.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 7 | 5.6% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 3.3K | 2.8% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 16.8K | 2.5% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 10.8K | 2.3% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 576 | 2.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 4.6K | 1.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 1.3K | 1.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 19.5K | 1.3% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 154 | 1.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 6.3K | 1.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 266 | 0.7% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 49 | 0.4% |
| kadantiscam | blocklist | domain | 49.2K | 210 | 0.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 114 | 0.4% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 15 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 3 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 22 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 12 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 38 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 11 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 1 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 211 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 14 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 14 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 142 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 5 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 7 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 33 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 103 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 24 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 4 | 0.0% |

</details>

---

### Blocklists UT1 Shortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 4.6K | Targets: 34 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 4.1K | 68.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 175 | 35.1% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 61 | 14.6% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 5 | 0.7% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 8 | 0.5% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 66 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 20 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 94 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 17 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 23 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 24 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 15 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 87 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 7 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 5 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 76 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 15 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 11 | 0.0% |

</details>

---

### Borestad_AbuseIPDB_S100_3d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 106.8K | Targets: 32 | Unique: 31.9K | Conflicts: 43</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 314 | 259 | 82.5% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1.5K | 77.8% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 1.5K | 77.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 6.6K | 66.2% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 856 | 65.3% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 3.1K | 60.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 952 | 58.5% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 7.9K | 56.8% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 8.2K | 54.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 170 | 44.5% |
| Greensnow | blocklist | ipv4 | 2.0K | 811 | 41.4% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 8.4K | 41.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 6.2K | 40.2% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 15.7K | 39.7% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 6.4K | 38.8% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 6 | 30.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 4.0K | 25.4% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 205 | 22.8% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 197 | 20.2% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 23 | 13.2% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 129 | 5.0% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 14 | 3.5% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 529 | 2.7% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 482 | 2.5% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 8 | 1.6% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 30 | 1.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 43 | 0.4% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 43 | 0.4% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 524 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 5 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 4 | 0.1% |

</details>

---

### Boutetnico_URL_Shorteners

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 418 | Targets: 21 | Unique: 209 | Conflicts: 23</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Korlabs_UrlShortener | blocklist | domain | 499 | 65 | 13.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 61 | 1.3% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 6 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 11 | 0.7% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 16 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 10 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 12 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 4 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 2 | 0.0% |

</details>

---

### BruteforceBlocker

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.9K | Targets: 23 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 1.9K | 96.2% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 100 | 31.8% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 1.8K | 13.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 153 | 9.4% |
| Greensnow | blocklist | ipv4 | 2.0K | 142 | 7.2% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 849 | 5.1% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 1.1K | 2.7% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 58 | 2.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 278 | 1.8% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 1.5K | 1.4% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 4 | 1.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 115 | 0.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 120 | 0.6% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 68 | 0.5% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 51 | 0.5% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 2 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 14 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 8 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 1 | 0.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 4 | 0.0% |

</details>

---

### CF_Torrent_Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 122 | Targets: 5 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 85 | 100.0% |
| Torrent Trackers | blocklist | domain | 519 | 105 | 20.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |

</details>

---

### CINSScore_BadGuys_Army

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 15.0K | Targets: 23 | Unique: 0 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 13.8K | 9.2K | 66.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 116 | 30.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 4.0K | 26.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 3.4K | 16.6% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 4.6K | 11.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 1.0K | 10.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 8.2K | 7.7% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 297 | 5.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 671 | 4.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 78 | 4.0% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 68 | 3.5% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 19 | 2.1% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 246 | 1.5% |
| Greensnow | blocklist | ipv4 | 2.0K | 29 | 1.5% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 17 | 1.0% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 1 | 0.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 47 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 2 | 0.2% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 34 | 0.2% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 16 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 16 | 0.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 25 | 0.0% |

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
| AdGuard DNS filter | blocklist | adguard | 213.8K | 9 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.5K | 4 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 55 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 1 | 0.0% |

</details>

---

### cyberhost_malware-blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 115.7K | Targets: 47 | Unique: 21.1K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 311 | 59.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 5.8K | 21.9% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 32.6K | 5.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 5 | 4.0% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 7 | 3.6% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 17.7K | 2.7% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 2.5K | 2.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 82 | 1.7% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 25.1K | 1.7% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 602 | 1.6% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3.3K | 1.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 171 | 1.3% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 143 | 1.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 2.0K | 0.9% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 143 | 0.8% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 169 | 0.6% |
| HaGeZi Pro | blocklist | domain | 240.0K | 928 | 0.4% |
| phishing_army | blocklist | domain | 146.2K | 628 | 0.4% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 2 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 284 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 36 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 19 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 164 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 463 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 42 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 183 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 17 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 42 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 13 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 637 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 11 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 37 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 5 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 19 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 15 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 5 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 320 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 73 | 0.0% |

</details>

---

### Dan Pollock's List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 13.1K | Targets: 55 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| YousList | blocklist | hostname | 625 | 108 | 17.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 13.0K | 13.7% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 48 | 12.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 426 | 11.9% |
| Adaway | blocklist | hostname | 6.5K | 408 | 6.2% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 1.1K | 5.9% |
| WaLLy3K | blocklist | domain | 350 | 20 | 5.7% |
| hufilter | blocklist | hostname | 92 | 5 | 5.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 19 | 5.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.6K | 4.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| hkamran80_smarttv | blocklist | domain | 294 | 9 | 3.1% |
| tranco | allowlist | domain_top | 500 | 10 | 2.0% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 10 | 1.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.6K | 1.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 190 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 9 | 1.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 2.4K | 1.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 365 | 1.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 2.5K | 1.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 550 | 0.8% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 280 | 0.7% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 992 | 0.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 552 | 0.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 133 | 0.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 24 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 221 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 67 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 20 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 122 | 0.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 2 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 50 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 4 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 13 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 1 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 171 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 627 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 9 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 36 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 5 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 4 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 35 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 681 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 15 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 79 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 24 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 14 | 0.0% |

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
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 7 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 1 | 0.0% |
| EasyList | blocklist | adguard | 73.9K | 1 | 0.0% |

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
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.3K | Targets: 17 | Unique: 215 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 6 | 30.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 14 | 8.0% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 856 | 0.8% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 5 | 0.6% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 4 | 0.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 50 | 0.3% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 88 | 0.2% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 14 | 0.1% |
| Greensnow | blocklist | ipv4 | 2.0K | 2 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 18 | 0.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 9 | 0.1% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 21 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 2 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 2 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 2 | 0.0% |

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
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.4K | Targets: 10 | Unique: 100 | Conflicts: 33</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 2.0K | 97.2% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 26 | 39.4% |
| DoH_IP_list | blocklist | ipv4 | 731 | 83 | 11.4% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 91 | 1.8% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 33 | 0.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 33 | 0.3% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 14 | 0.0% |

</details>

---

### DoH_IP_blocklists

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.7K | Targets: 12 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 1.5K | 43.3% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1.5K | 9.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 18 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 1 | 0.0% |

</details>

---

### DoH_IP_list

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 731 | Targets: 7 | Unique: 0 | Conflicts: 22</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 26 | 39.4% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 559 | 11.0% |
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 84 | 4.1% |
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 83 | 3.5% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 22 | 0.2% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 22 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |

</details>

---

### DoH_VPN_Proxy_Bypass

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 15.4K | Targets: 10 | Unique: 11.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3.3K | 92.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 60 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 96 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 10 | 0.0% |
| EasyList | blocklist | adguard | 73.9K | 3 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.5K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 11 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 23 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 40 | 0.0% |

</details>

---

### DoH_VPN_Proxy_Bypass

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.4K | Targets: 38 | Unique: 9.5K | Conflicts: 12</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3.3K | 92.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 1.5K | 88.3% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 1 | 5.6% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 60 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 270 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 96 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 11 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 14 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 483 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 49 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 3 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 5 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 11 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 10 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 10 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 11 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 20 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 5 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 40 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 7 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 40 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 10 | 0.0% |

</details>

---

### DShield

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.1K | Targets: 18 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 5.1K | 32.3% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 5.1K | 24.9% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 929 | 9.3% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 3.1K | 7.9% |
| Greensnow | blocklist | ipv4 | 2.0K | 144 | 7.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 532 | 3.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 3.1K | 2.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 9 | 2.4% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 36 | 2.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 297 | 2.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 41 | 0.2% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 36 | 0.2% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1 | 0.1% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 1 | 0.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 1 | 0.1% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 17 | 0.0% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 1 | 0.0% |

</details>

---

### Easy Privacy

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 56.5K | Targets: 19 | Unique: 14.5K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | allowlist | adguard | 1 | 1 | 100.0% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 91.8% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 74.1% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 164 | 44.6% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 28.9K | 13.5% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 79 | 5.9% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 2.5K | 3.5% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 45 | 3.4% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 6.3K | 3.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 343 | 0.9% |
| abpvn_hosts | blocklist | adguard | 1.0K | 2 | 0.2% |
| CJX Annoyance | blocklist | adguard | 1.8K | 4 | 0.2% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 3 | 0.2% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 10 | 0.1% |
| EasyList | blocklist | adguard | 73.9K | 11 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 3 | 0.0% |
| AdBlockID | blocklist | adguard | 3.8K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 32 | 0.0% |

</details>

---

### EasyList

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 73.9K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 70.9K | 40.7K | 57.3% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 54.2K | 25.3% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 40.7K | 19.1% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 142 | 10.6% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 49 | 3.3% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 3.7K | 2.8% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 667 | 1.8% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 2 | 0.5% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 69 | 0.4% |
| abpvn_hosts | blocklist | adguard | 1.0K | 3 | 0.3% |
| RedDragonWebDesign_block-everything | blocklist | adguard | 699 | 1 | 0.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 11 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 5 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 2 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.5K | 11 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 145.8K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 43 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 3 | 0.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 1 | 0.0% |

</details>

---

### EmergingThreats_CompromisedIPs

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.0K | Targets: 23 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1.9K | 97.7% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 99 | 31.5% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 1.8K | 13.0% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 145 | 8.9% |
| Greensnow | blocklist | ipv4 | 2.0K | 138 | 7.0% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 821 | 4.9% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 1.1K | 2.7% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 57 | 2.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 274 | 1.8% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 1.5K | 1.4% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 4 | 1.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 115 | 0.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 121 | 0.6% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 78 | 0.5% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 48 | 0.5% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 2 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 13 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 3 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 9 | 0.0% |

</details>

---

### ET_fwip

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5 | Targets: 1 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 5 | 0.0% |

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
<summary>List Type: allowlist | Source Type: domain | Total: 1.7K | Targets: 41 | Unique: 1.2K | Conflicts: 209</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| Dogino_Discord_Official | allowlist | domain | 43 | 14 | 32.6% |
| local_source_domain_allowlist | allowlist | domain | 42 | 13 | 31.0% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 2 | 28.6% |
| AdGuardTeam_HttpsExclusions_mac | allowlist | domain | 11 | 3 | 27.3% |
| tranco | allowlist | domain_top | 500 | 120 | 24.0% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 2 | 11.1% |
| AdGuardTeam_HttpsExclusions_windows | allowlist | domain | 9 | 1 | 11.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 56 | 7.8% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 11 | 2.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 10 | 2.0% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 3 | 1.6% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 9 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 6 | 0.2% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 3 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 8 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 42 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 11 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 4 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 3 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |

</details>

---

### FabrizioSalmi_DNS

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 66 | Targets: 7 | Unique: 0 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_list | blocklist | ipv4 | 731 | 26 | 3.6% |
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 26 | 1.3% |
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 26 | 1.1% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 33 | 0.7% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 16 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 16 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 4 | 0.0% |

</details>

---

### FakeWebshopListHUN

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 8.2K | Targets: 19 | Unique: 4.8K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hufilter | blocklist | hostname | 92 | 8 | 8.7% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3.2K | 0.7% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 25 | 0.4% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 14 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 14 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 21 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 23 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 23 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 26 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 20 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 7 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 15 | 0.0% |

</details>

---

### Firehol_Botscout_1d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 174 | Targets: 12 | Unique: 102 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 14 | 1.1% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 3 | 0.6% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 5 | 0.5% |
| Greensnow | blocklist | ipv4 | 2.0K | 1 | 0.1% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 1 | 0.1% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 11 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 2 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 2 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 1 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 8 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 23 | 0.0% |

</details>

---

### Firehol_CleanTalk

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 494 | Targets: 8 | Unique: 474 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 3 | 1.7% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 1 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 2 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 8 | 0.0% |

</details>

---

### Firehol_CleanTalk_Top20

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 20 | Targets: 6 | Unique: 4 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 6 | 0.5% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 1 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 1 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 6 | 0.0% |

</details>

---

### Firehol_GPF_Comics

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 974 | Targets: 21 | Unique: 531 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 5 | 2.9% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 23 | 0.8% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 2 | 0.5% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 4 | 0.4% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 4 | 0.3% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 31 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 197 | 0.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 2 | 0.1% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 58 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 9 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 18 | 0.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 11 | 0.1% |
| Greensnow | blocklist | ipv4 | 2.0K | 2 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 23 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 41 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 1 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 2 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 3 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 5 | 0.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |

</details>

---

### Firehol_level1

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 4.6K | Targets: 2 | Unique: 1.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| spamhaus_drop | blocklist | cidr_ipv4 | 1.8K | 1.6K | 89.8% |
| ET_fwip | blocklist | cidr_ipv4 | 1.8K | 1.6K | 89.5% |

</details>

---

### Firehol_level2

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 16.6K | Targets: 31 | Unique: 0 | Conflicts: 280</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DShield | blocklist | ipv4_range_expand | 5.1K | 5.1K | 100.0% |
| Greensnow | blocklist | ipv4 | 2.0K | 1.6K | 81.7% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 728 | 81.0% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 231 | 73.6% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 1.1K | 65.3% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 849 | 43.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 821 | 41.6% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 5.7K | 37.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 7.3K | 35.5% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 2.2K | 22.3% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 6.3K | 16.0% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 1.0K | 7.5% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 26 | 6.8% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 6.4K | 6.0% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 8 | 4.6% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 118 | 4.6% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 671 | 4.5% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 280 | 2.4% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 280 | 2.4% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 62 | 2.3% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 18 | 1.8% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 14 | 1.1% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 2 | 0.5% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 72 | 0.4% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 39 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 1 | 0.0% |
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 78 | 0.0% |
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 1 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 1 | 0.0% |

</details>

---

### Firehol_level3

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 13.8K | Targets: 30 | Unique: 0 | Conflicts: 54</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DShield | blocklist | ipv4_range_expand | 5.1K | 5.1K | 100.0% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 46 | 100.0% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1.8K | 93.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 1.8K | 90.9% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 9.2K | 61.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 7.3K | 46.0% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 97 | 30.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 87 | 22.8% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 2.8K | 18.4% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 6.5K | 16.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 1.6K | 15.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 152 | 9.3% |
| Greensnow | blocklist | ipv4 | 2.0K | 175 | 8.9% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 8.4K | 7.9% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 1.0K | 6.2% |
| local_source_ipv4_allowlist | allowlist | ipv4 | 62 | 3 | 4.8% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 31 | 3.2% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 22 | 2.4% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 58 | 2.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 127 | 0.6% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 51 | 0.4% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 51 | 0.4% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 65 | 0.3% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 2 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 8 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 154 | 0.1% |
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 1 | 0.0% |

</details>

---

### Firehol_SocksProxy_7d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.7K | Targets: 15 | Unique: 2.1K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 83 | 20.5% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 23 | 2.4% |
| Greensnow | blocklist | ipv4 | 2.0K | 35 | 1.8% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 62 | 0.4% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 328 | 0.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 11 | 0.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 1 | 0.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 30 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 14 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 3 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 2 | 0.0% |

</details>

---

### Firehol_SSLProxies_1d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 405 | Targets: 7 | Unique: 246 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 83 | 3.0% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 2 | 0.2% |
| Greensnow | blocklist | ipv4 | 2.0K | 1 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 2 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 54 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 14 | 0.0% |

</details>

---

### Frogeye-firstparty-trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.1K | Targets: 18 | Unique: 6.2K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 325 | 2.1% |
| Adaway | blocklist | hostname | 6.5K | 89 | 1.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.5K | 1.2% |
| YousList | blocklist | hostname | 625 | 5 | 0.8% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1.8K | 0.8% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 2.3K | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 20 | 0.6% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| HaGeZi Pro | blocklist | domain | 240.0K | 1.1K | 0.5% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 356 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 54 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 133 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 24 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 13 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 51 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 12 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 99 | 0.0% |

</details>

---

### GetAdmiral Domains Filter List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.6K | Targets: 19 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-annoyance | blocklist | domain | 352 | 289 | 82.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 390 | 10.9% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 487 | 1.5% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 203 | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 1.6K | 0.7% |
| HaGeZi Pro | blocklist | domain | 240.0K | 1.6K | 0.7% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1.5K | 0.7% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 396 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 583 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 186 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 26 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 65 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 4 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 2 | 0.0% |

</details>

---

### GetAdmiral Domains Filter List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.6K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1.5K | 54.0% |
| Easy Privacy | blocklist | adguard | 56.5K | 1.5K | 2.6% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 1.6K | 0.7% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 1.5K | 0.7% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 26 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 65 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 2 | 0.0% |

</details>

---

### GlobalAntiScamOrg-blocklist-domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 11.2K | Targets: 20 | Unique: 7.5K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3.6K | 0.8% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 5 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 13 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1 | 0.0% |

</details>

---

### Greensnow

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.0K | Targets: 25 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 314 | 45 | 14.3% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 101 | 11.2% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 1.6K | 9.6% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 120 | 7.4% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 142 | 7.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 138 | 7.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 144 | 2.8% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 248 | 2.5% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 716 | 1.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 225 | 1.4% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 35 | 1.3% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 160 | 1.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 165 | 1.1% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 4 | 1.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 175 | 0.9% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 811 | 0.8% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 17 | 0.7% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 1 | 0.6% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 2 | 0.2% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 1 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 2 | 0.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 29 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 8 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 16 | 0.0% |

</details>

---

### HaGeZi Amazon Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 372 | Targets: 18 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 4 | 1.4% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 90 | 0.5% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 17 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 165 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 312 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 26 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 19 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 60 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 11 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 46 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 36 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 6 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 21 | 0.0% |

</details>

---

### HaGeZi Apple Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 97 | Targets: 13 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 8 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 12 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 6 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 9 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 7 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 20 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 34 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 58 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 17 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 7 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 17 | 0.0% |

</details>

---

### HaGeZi DNS TIF Mini

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 129.7K | Targets: 55 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 435 | 82.5% |
| phishing_army | blocklist | domain | 146.2K | 54.2K | 37.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 74.2K | 34.9% |
| kadantiscam | blocklist | domain | 49.2K | 12.2K | 24.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6.5K | 23.7% |
| quidsup_notrack-malware | blocklist | domain | 125 | 24 | 19.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 2.4K | 17.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 34.8K | 14.5% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 12.8K | 13.5% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 31.8K | 13.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 42 | 8.4% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 45 | 6.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 4.2K | 5.9% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 11 | 5.7% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1.1K | 3.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 487 | 2.7% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 136 | 2.2% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 2.5K | 2.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 4.6K | 2.2% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 105 | 2.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 94 | 2.1% |
| YousList | blocklist | hostname | 625 | 13 | 2.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.6K | 1.8% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 476 | 1.8% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 221 | 1.7% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 94 | 1.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 57 | 1.6% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 148 | 1.3% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 244 | 1.3% |
| Spam404 | blocklist | domain | 8.1K | 105 | 1.3% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 11 | 0.8% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 108 | 0.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 490 | 0.6% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 96 | 0.6% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 150 | 0.5% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 3.0K | 0.5% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 3.2K | 0.5% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.8K | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 28 | 0.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 4.4K | 0.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 49 | 0.3% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 20 | 0.2% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 2 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1.0K | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 2 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 85 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 260 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 113 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 4 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 4 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 4 | 0.0% |

</details>

---

### HaGeZi DNS TIF Mini

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 129.7K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| RPiList_specials-phishing | blocklist | adguard | 145.8K | 53.7K | 36.9% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 74.2K | 34.9% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 3.2K | 882 | 27.5% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 56.8K | 6.5% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 4.2K | 5.9% |
| EasyList | blocklist | adguard | 73.9K | 3.7K | 5.0% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 45 | 3.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 1.1K | 3.0% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 4.6K | 2.2% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 11 | 0.8% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 96 | 0.6% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 49 | 0.3% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 3 | 0.2% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 2 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.5K | 32 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 4 | 0.1% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 1 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 2 | 0.1% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2 | 0.1% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 3 | 0.0% |

</details>

---

### HaGeZi Encrypted DNS Servers

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 3.6K | Targets: 6 | Unique: 260 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 3.3K | 21.3% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 4 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 9 | 0.0% |

</details>

---

### HaGeZi Encrypted DNS Servers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.6K | Targets: 12 | Unique: 0 | Conflicts: 9</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 1.5K | 93.3% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 3.3K | 21.3% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 6 | 0.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 4 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 65 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 9 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 26 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 2 | 0.0% |

</details>

---

### HaGeZi Gambling Only Domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 765.2K | Targets: 39 | Unique: 751.6K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1.1K | 42.5% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2.6K | 6.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 3.6K | 3.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 1.0K | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 795 | 0.4% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 320 | 0.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.6K | 0.3% |
| HaGeZi Pro | blocklist | domain | 240.0K | 420 | 0.2% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 1 | 0.2% |
| kadantiscam | blocklist | domain | 49.2K | 74 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 6 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 14 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 21 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 17 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 668 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 111 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 12 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 142 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 7 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 709 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 11 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 158 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 19 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 3 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 28 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 8 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 24 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 10 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 3 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 3 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 19 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 1 | 0.0% |

</details>

---

### HaGeZi Microsoft Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 399 | Targets: 15 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Dan Pollock's List | blocklist | hostname | 13.1K | 48 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 33 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 10 | 0.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 70 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 348 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 138 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 21 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 44 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 26 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 57 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 25 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 10 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 20 | 0.0% |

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
<summary>List Type: blocklist | Source Type: domain | Total: 240.0K | Targets: 68 | Unique: 0 | Conflicts: 40</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 368 | 98.7% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.6K | 98.4% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 348 | 87.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 61.3K | 86.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 298 | 84.7% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 312 | 83.9% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.9K | 82.2% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 558 | 78.4% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| hufilter | blocklist | hostname | 92 | 64 | 69.6% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 58 | 59.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 73 | 58.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 99.2K | 46.6% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 87.3K | 41.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 114 | 38.8% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 6.9K | 38.8% |
| WaLLy3K | blocklist | domain | 350 | 123 | 35.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 10.8K | 33.8% |
| YousList | blocklist | hostname | 625 | 200 | 32.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 8.4K | 30.8% |
| Adaway | blocklist | hostname | 6.5K | 1.8K | 27.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 34.8K | 26.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 49.6K | 24.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 119 | 22.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.5K | 18.8% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2.3K | 15.4% |
| Spam404 | blocklist | domain | 8.1K | 1.2K | 15.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 11.3K | 14.9% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 13.5K | 14.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 1.9K | 13.5% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 4.7K | 12.4% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 18 | 9.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 45 | 9.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1.1K | 7.3% |
| kadantiscam | blocklist | domain | 49.2K | 3.3K | 6.8% |
| tranco | allowlist | domain_top | 500 | 33 | 6.6% |
| phishing_army | blocklist | domain | 146.2K | 5.2K | 3.6% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 31 | 2.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 98 | 2.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 87 | 1.9% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4.6K | 1.9% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 204 | 1.8% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 65 | 1.8% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 270 | 1.8% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 5.3K | 1.7% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 62 | 1.6% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 62 | 1.6% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 90 | 1.5% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 92 | 1.5% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 260 | 1.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 226 | 1.2% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 18 | 1.1% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 666 | 0.9% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 25 | 0.9% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 559 | 0.9% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 928 | 0.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 6 | 0.8% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 140 | 0.5% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.7K | 0.4% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 1.8K | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 1.9K | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 26 | 0.3% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 612 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 3.3K | 0.2% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 420 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 39 | 0.0% |

</details>

---

### HaGeZi Xiaomi Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 373 | Targets: 14 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| HaGeZi Pro | blocklist | domain | 240.0K | 368 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 21 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 110 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 25 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 23 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 16 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 8 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 88 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 3 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 3 | 0.0% |

</details>

---

### HaGeZi_DoH

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.1K | Targets: 10 | Unique: 0 | Conflicts: 33</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 2.0K | 83.8% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 26 | 39.4% |
| DoH_IP_list | blocklist | ipv4 | 731 | 84 | 11.5% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 93 | 1.8% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 33 | 0.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 33 | 0.3% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 13 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 1 | 0.0% |

</details>

---

### HaGeZi_TIF

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 39.5K | Targets: 30 | Unique: 0 | Conflicts: 39</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | ipv4 | 5 | 5 | 100.0% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 213 | 67.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 1.0K | 63.8% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 3.1K | 61.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 217 | 56.8% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1.1K | 55.8% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 1.1K | 54.2% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 5.4K | 53.6% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 6.3K | 38.0% |
| Greensnow | blocklist | ipv4 | 2.0K | 716 | 36.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 6.5K | 31.6% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 4.6K | 30.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 4.1K | 26.9% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 3.7K | 26.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 4.2K | 26.8% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 3.1K | 16.1% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 136 | 15.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 15.7K | 14.7% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 5 | 10.9% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 88 | 6.7% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 11 | 6.3% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 58 | 6.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 88 | 3.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 351 | 1.8% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 14 | 0.5% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 39 | 0.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 39 | 0.3% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 13 | 0.3% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 627 | 0.2% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 1 | 0.0% |

</details>

---

### hkamran80_smarttv

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 294 | Targets: 23 | Unique: 0 | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 4 | 1.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 23 | 0.6% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 3 | 0.4% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 1 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 21 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 30 | 0.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 53 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 45 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 20 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 21 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 114 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 96 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 17 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 15 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 21 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 104 | 0.0% |

</details>

---

### hufilter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 92 | Targets: 24 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 8 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 79 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 14 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 11 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 79 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 3 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 11 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 16 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 70 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 6 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 31 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 64 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |

</details>

---

### iam-py-test_my-filters-001-antitypo

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 833 | Targets: 3 | Unique: 827 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 4 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 1 | 0.0% |

</details>

---

### jarelllama_Scam-Blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 468.7K | Targets: 55 | Unique: 425.5K | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| FakeWebshopListHUN | blocklist | domain | 8.2K | 3.2K | 39.4% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 3.6K | 32.4% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 692 | 11.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 12 | 9.6% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 1.0K | 7.4% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 10.8K | 4.5% |
| hufilter | blocklist | hostname | 92 | 4 | 4.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 166 | 3.3% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 118 | 2.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 514 | 1.9% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 76 | 1.7% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 8 | 1.5% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 1.8K | 1.4% |
| YousList | blocklist | hostname | 625 | 7 | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 2.3K | 1.1% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 2 | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 25 | 0.7% |
| phishing_army | blocklist | domain | 146.2K | 975 | 0.7% |
| HaGeZi Pro | blocklist | domain | 240.0K | 1.7K | 0.7% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 3.9K | 0.6% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 637 | 0.6% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 115 | 0.6% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 94 | 0.5% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 2.4K | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 723 | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 5.3K | 0.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 181 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 34 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 129 | 0.3% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 35 | 0.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 4 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 17 | 0.2% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1.6K | 0.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 179 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 30 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 70 | 0.2% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 4 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 185 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 50 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 41 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 20 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 47 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 261 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 5 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 62 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 20 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 9 | 0.0% |

</details>

---

### kadantiscam

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 49.2K | Targets: 41 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 43.6K | 45.8% |
| phishing_army | blocklist | domain | 146.2K | 21.9K | 15.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 12.2K | 9.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 10.9K | 5.1% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 401 | 2.9% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 3 | 1.6% |
| HaGeZi Pro | blocklist | domain | 240.0K | 3.3K | 1.4% |
| Spam404 | blocklist | domain | 8.1K | 21 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 9 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 14 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 24 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 57 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 14 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 210 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 50 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 7 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 15 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 64 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 10 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 26 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 83 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 29 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 12 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 13 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 63 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 41 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 4 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 74 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 37 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 19 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |

</details>

---

### Korlabs_UrlShortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 499 | Targets: 33 | Unique: 0 | Conflicts: 23</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 65 | 15.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 175 | 3.8% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 128 | 2.1% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 7 | 1.0% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 10 | 0.6% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 1 | 0.5% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 3 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 3 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 15 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 49 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 12 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 5 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 4 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 9 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 5 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 17 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 42 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 4 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 45 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |

</details>

---

### local_adg_blocklist

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 7 | Targets: 4 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 70.9K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 2 | 0.0% |

</details>

---

### local_ai_allowlist

<details>
<summary>List Type: allowlist | Source Type: ipv4 | Total: 50 | Targets: 1 | Unique: 0 | Conflicts: 50</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_blocklist | blocklist | ipv4_from_domain | 50 | 50 | 100.0% |

</details>

---

### local_ai_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 24 | Targets: 5 | Unique: 0 | Conflicts: 26</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_blocklist | blocklist | domain | 24 | 24 | 100.0% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |

</details>

---

### local_ai_blocklist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 50 | Targets: 1 | Unique: 0 | Conflicts: 50</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_allowlist | allowlist | ipv4_from_domain | 50 | 50 | 100.0% |

</details>

---

### local_ai_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 24 | Targets: 5 | Unique: 0 | Conflicts: 29</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_allowlist | allowlist | domain | 24 | 24 | 100.0% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1 | 0.0% |

</details>

---

### local_domain_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 7 | Targets: 21 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 6 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 5 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 5 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 3 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 5 | 0.0% |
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
| HaGeZi Pro | blocklist | domain | 240.0K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |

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
| Firehol_level3 | blocklist | ipv4 | 13.8K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 1 | 0.0% |

</details>

---

### Malicious URL Blocklist (URLHaus)

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 3.2K | Targets: 6 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Big | blocklist | adguard | 212.8K | 2.1K | 1.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 882 | 0.7% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 160 | 0.4% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 3.2K | 0.4% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 1 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 145.8K | 4 | 0.0% |

</details>

---

### Maltrail_StaticTrails

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 260.9K | Targets: 38 | Unique: 245.7K | Conflicts: 3</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 4.5K | 86.1% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 23 | 50.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 7.9K | 40.0% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 54 | 13.3% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 328 | 12.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 4 | 6.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4_cidr_expand | 100 | 6 | 6.0% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 41 | 4.2% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 11 | 3.5% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 476 | 2.5% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 21 | 1.6% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 627 | 1.6% |
| local_source_ipv4_allowlist | allowlist | ipv4 | 62 | 1 | 1.6% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 8 | 0.9% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 141 | 0.9% |
| Greensnow | blocklist | ipv4 | 2.0K | 16 | 0.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 11 | 0.7% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 19 | 0.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 154 | 0.7% |
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 14 | 0.6% |
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 13 | 0.6% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 1 | 0.6% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 524 | 0.5% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 2 | 0.5% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 78 | 0.5% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.6K | 45 | 0.5% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 56 | 0.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 44 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| DoH_IP_list | blocklist | ipv4 | 731 | 2 | 0.3% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 48 | 0.3% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 17 | 0.3% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 4 | 0.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 3 | 0.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 25 | 0.2% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 6 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 2 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 2 | 0.0% |

</details>

---

### Maltrail_StaticTrails

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.5M | Targets: 60 | Unique: 460.3K | Conflicts: 25</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 650.2K | 97.6% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 4.0K | 80.6% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 273.4K | 48.4% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5.0K | 27.5% |
| quidsup_notrack-malware | blocklist | domain | 125 | 34 | 27.2% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 25.1K | 21.7% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 4.8K | 18.1% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 49 | 9.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 19.5K | 8.1% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 11 | 6.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2.2K | 5.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1.5K | 5.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 681 | 5.2% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 4.4K | 3.4% |
| WaLLy3K | blocklist | domain | 350 | 12 | 3.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 483 | 3.1% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 12 | 2.9% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 265 | 2.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 4.0K | 1.9% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 9 | 1.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.1K | 1.4% |
| HaGeZi Pro | blocklist | domain | 240.0K | 3.3K | 1.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 1.3K | 1.3% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| Spam404 | blocklist | domain | 8.1K | 99 | 1.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5.3K | 1.1% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 7 | 1.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 297 | 0.9% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 114 | 0.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1.1K | 0.6% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 74 | 0.5% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 24 | 0.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 322 | 0.5% |
| Adaway | blocklist | hostname | 6.5K | 24 | 0.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 26 | 0.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| phishing_army | blocklist | domain | 146.2K | 430 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 542 | 0.3% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 23 | 0.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 222 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 1 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 64 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 39 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 33 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 10 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 709 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 13 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |

</details>

---

### Maltrail_StaticTrails_Domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 665.9K | Targets: 45 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 3.8K | 77.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 650.2K | 44.2% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5.0K | 27.3% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 114.6K | 20.3% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 17.7K | 15.3% |
| quidsup_notrack-malware | blocklist | domain | 125 | 18 | 14.4% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 2.3K | 8.5% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 43 | 8.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 16.8K | 7.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 627 | 4.8% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1.2K | 3.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 3.2K | 2.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 429 | 1.6% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 127 | 1.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 1.0K | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 2.3K | 1.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 1.9K | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 4 | 0.8% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3.9K | 0.8% |
| Spam404 | blocklist | domain | 8.1K | 45 | 0.6% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 90 | 0.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 581 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 192 | 0.3% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 327 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 86 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 14 | 0.1% |
| phishing_army | blocklist | domain | 146.2K | 175 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 18 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 158 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 5 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 53 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 4 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 14 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 10 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 3 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |

</details>

---

### malware-filter_phishing-filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 14.0K | Targets: 31 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 130 | 67.4% |
| phishing_army | blocklist | domain | 146.2K | 10.5K | 7.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 10.6K | 5.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 15 | 3.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 2.4K | 1.8% |
| HaGeZi Pro | blocklist | domain | 240.0K | 1.9K | 0.8% |
| kadantiscam | blocklist | domain | 49.2K | 401 | 0.8% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 245 | 0.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 20 | 0.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 2 | 0.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 17 | 0.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.0K | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 17 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 143 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 154 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 116 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 74 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 83 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 34 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 10 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 90 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |

</details>

---

### OISD Blocklist Big

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 212.8K | Targets: 26 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 70.9K | 70.9K | 99.9% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.6K | 97.8% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 72.2% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 3.2K | 2.1K | 65.1% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 798 | 59.6% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 74.2K | 57.2% |
| EasyList | blocklist | adguard | 73.9K | 40.7K | 55.0% |
| local_adg_blocklist | blocklist | adguard | 7 | 3 | 42.9% |
| RPiList_specials-phishing | blocklist | adguard | 145.8K | 60.3K | 41.4% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 528 | 39.5% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 69.6K | 32.6% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 64 | 17.4% |
| Easy Privacy | blocklist | adguard | 56.5K | 6.3K | 11.2% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 3.9K | 10.3% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 62.7K | 7.2% |
| CJX Annoyance | blocklist | adguard | 1.8K | 55 | 3.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 30 | 2.9% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 35 | 2.4% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 17 | 1.2% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 62 | 0.8% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 130 | 0.7% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 9 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 40 | 0.3% |
| AdBlockID | blocklist | adguard | 3.8K | 9 | 0.2% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 7 | 0.1% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 1 | 0.1% |

</details>

---

### OISD Blocklist Big

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 212.8K | Targets: 68 | Unique: 0 | Conflicts: 21</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 70.9K | 99.9% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.6K | 98.5% |
| hufilter | blocklist | hostname | 92 | 79 | 85.9% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 452 | 85.8% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 299 | 84.9% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 10.6K | 75.9% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 528 | 74.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.4K | 65.9% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 74.2K | 57.2% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 86 | 44.6% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| phishing_army | blocklist | domain | 146.2K | 61.1K | 41.8% |
| HaGeZi Pro | blocklist | domain | 240.0K | 99.2K | 41.3% |
| YousList | blocklist | hostname | 625 | 245 | 39.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 46 | 36.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 104 | 35.4% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 6.2K | 34.5% |
| WaLLy3K | blocklist | domain | 350 | 118 | 33.7% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 69.6K | 32.7% |
| Adaway | blocklist | hostname | 6.5K | 2.1K | 32.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 8.1K | 25.5% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 88 | 23.6% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6.3K | 23.2% |
| kadantiscam | blocklist | domain | 49.2K | 10.9K | 22.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 19.7K | 20.7% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 20 | 20.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 15.1K | 20.0% |
| Spam404 | blocklist | domain | 8.1K | 1.5K | 18.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.4K | 18.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 35.9K | 17.7% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 38.9K | 16.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 57 | 14.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 3.9K | 10.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.5K | 9.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 36 | 9.7% |
| tranco | allowlist | domain_top | 500 | 14 | 2.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 12 | 2.4% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 133 | 2.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 204 | 1.8% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 2.0K | 1.7% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 463 | 1.7% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 17 | 1.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 38 | 1.0% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 7 | 1.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 38 | 1.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 130 | 0.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 99 | 0.7% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 380 | 0.6% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 443 | 0.6% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 2.3K | 0.5% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 1.4K | 0.5% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 17 | 0.4% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 2.1K | 0.4% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 9 | 0.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 14 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 23 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 40 | 0.3% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 9 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 4.0K | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 2.3K | 0.3% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 44 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 13 | 0.2% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 795 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 300 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 1 | 0.1% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 45 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |

</details>

---

### OISD Blocklist NSFW Small

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 18.3K | Targets: 38 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 5.4K | 8.8% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 5.9K | 7.6% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 11.7K | 5.4% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 26 | 1.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 23 | 0.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 56 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 130 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 18 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 115 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 226 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 101 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 8 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 1 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 219 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 54 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 13 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 7 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 4 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 6 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 5 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 22 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 10 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 20 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 32 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 49 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 12 | 0.0% |

</details>

---

### OISD Blocklist NSFW Small

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 18.3K | Targets: 10 | Unique: 17.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 26 | 1.8% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 115 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 101 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 54 | 0.1% |
| EasyList | blocklist | adguard | 73.9K | 69 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 130 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 8 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 49 | 0.0% |

</details>

---

### OISD Blocklist Small

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 70.9K | Targets: 63 | Unique: 0 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hufilter | blocklist | hostname | 92 | 79 | 85.9% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 528 | 74.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1.6K | 45.1% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 70.9K | 33.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 64.4K | 30.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 61.3K | 25.5% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 4.5K | 25.4% |
| quidsup_notrack-malware | blocklist | domain | 125 | 24 | 19.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 5.7K | 17.8% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 17 | 17.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 29.3K | 14.4% |
| YousList | blocklist | hostname | 625 | 83 | 13.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.3K | 12.3% |
| Adaway | blocklist | hostname | 6.5K | 685 | 10.5% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 26 | 7.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.1K | 7.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 25 | 6.3% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 23 | 6.2% |
| hkamran80_smarttv | blocklist | domain | 294 | 15 | 5.1% |
| WaLLy3K | blocklist | domain | 350 | 17 | 4.9% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1.7K | 4.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 550 | 4.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 65 | 4.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.0K | 3.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 3.5K | 3.7% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 4.2K | 3.2% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 11 | 3.0% |
| tranco | allowlist | domain_top | 500 | 11 | 2.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 5 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 101 | 0.6% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 74 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 6 | 0.4% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 1.2K | 0.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 212 | 0.3% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 253 | 0.3% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 51 | 0.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 118 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 7 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 26 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 1 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 11 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 164 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 146 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 38 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 86 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 11 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 3 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 322 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 181 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 4 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 9 | 0.0% |

</details>

---

### OISD Blocklist Small

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 70.9K | Targets: 24 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 802 | 59.9% |
| EasyList | blocklist | adguard | 73.9K | 40.7K | 55.0% |
| local_adg_blocklist | blocklist | adguard | 7 | 3 | 42.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 528 | 39.5% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 70.9K | 33.3% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 64.4K | 30.1% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 42 | 11.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 1.7K | 4.5% |
| Easy Privacy | blocklist | adguard | 56.5K | 2.5K | 4.4% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 65 | 4.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 4.2K | 3.2% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 58 | 2.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 22 | 2.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 26 | 1.8% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 101 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 6 | 0.4% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 20 | 0.3% |
| CJX Annoyance | blocklist | adguard | 1.8K | 3 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 11 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 4 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 80 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 145.8K | 3 | 0.0% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 3.2K | 1 | 0.0% |

</details>

---

### OpenPhish_Feed

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 193 | Targets: 15 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 130 | 0.9% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 23 | 0.1% |
| phishing_army | blocklist | domain | 146.2K | 178 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 11 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 18 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 3 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 7 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 2 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 86 | 0.0% |

</details>

---

### pexcn Torrent Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 85 | Targets: 5 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| CF_Torrent_Trackers | blocklist | domain_url | 122 | 85 | 69.7% |
| Torrent Trackers | blocklist | domain | 519 | 77 | 14.8% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |

</details>

---

### ph00lt0_blocklist

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 37.7K | Targets: 24 | Unique: 25.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_adg_blocklist | blocklist | adguard | 7 | 2 | 28.6% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 72 | 5.4% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 3.2K | 160 | 5.0% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 35 | 2.6% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 1.7K | 2.4% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 7 | 1.9% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 3.9K | 1.8% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 26 | 1.6% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 2.4K | 1.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 1.1K | 0.9% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 25 | 0.9% |
| EasyList | blocklist | adguard | 73.9K | 667 | 0.9% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 11 | 0.7% |
| Easy Privacy | blocklist | adguard | 56.5K | 343 | 0.6% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 60 | 0.4% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 54 | 0.3% |
| RPiList_specials-phishing | blocklist | adguard | 145.8K | 404 | 0.3% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 1.4K | 0.2% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 2 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 2 | 0.0% |
| AdBlockID | blocklist | adguard | 3.8K | 1 | 0.0% |

</details>

---

### ph00lt0_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 37.7K | Targets: 76 | Unique: 0 | Conflicts: 165</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 701 | 19.6% |
| tranco | allowlist | domain_top | 500 | 81 | 16.2% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 47 | 13.4% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 23 | 11.9% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 49 | 9.8% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 51 | 9.7% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 1.5K | 8.6% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.3K | 8.4% |
| quidsup_notrack-malware | blocklist | domain | 125 | 10 | 8.0% |
| Adaway | blocklist | hostname | 6.5K | 520 | 8.0% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 7 | 7.2% |
| YousList | blocklist | hostname | 625 | 42 | 6.7% |
| hufilter | blocklist | hostname | 92 | 6 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2.0K | 6.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 17 | 5.8% |
| WaLLy3K | blocklist | domain | 350 | 19 | 5.4% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 146 | 5.4% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 35 | 4.9% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 27 | 3.7% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 42 | 2.5% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 10 | 2.5% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 10 | 2.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 1.7K | 2.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.4K | 2.2% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 2 | 2.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 280 | 2.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 4.7K | 2.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.4K | 1.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 3.9K | 1.8% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 245 | 1.8% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 472 | 1.8% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 6 | 1.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 26 | 1.6% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 1.6K | 1.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 66 | 1.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 2.4K | 1.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 5.5K | 1.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 58 | 1.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 1.1K | 0.9% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 3 | 0.8% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 166 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 602 | 0.5% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 17 | 0.4% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 17 | 0.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 60 | 0.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 54 | 0.3% |
| phishing_army | blocklist | domain | 146.2K | 405 | 0.3% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 2.6K | 0.3% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 24 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 10 | 0.2% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2.2K | 0.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 21 | 0.2% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 1.2K | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 266 | 0.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 3 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 96 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 50 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 79 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 7 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 2 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 5 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 78 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 129 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 9 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 60 | 0.0% |

</details>

---

### phishing_army

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 146.2K | Targets: 35 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 178 | 92.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 10.5K | 75.0% |
| kadantiscam | blocklist | domain | 49.2K | 21.9K | 44.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 54.2K | 41.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 61.1K | 28.7% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 60.8K | 25.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 20.7K | 21.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 17 | 3.4% |
| HaGeZi Pro | blocklist | domain | 240.0K | 5.2K | 2.2% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 405 | 1.1% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 628 | 0.5% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 23 | 0.5% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 16 | 0.3% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 1 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 975 | 0.2% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 429 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 29 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 4 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 19 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 175 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 430 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 8 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 63 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 12 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |

</details>

---

### Public_DNS4

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.1K | Targets: 14 | Unique: 4.2K | Conflicts: 28</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_list | blocklist | ipv4 | 731 | 559 | 76.5% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 33 | 50.0% |
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 93 | 4.5% |
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 91 | 3.8% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 28 | 0.2% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 28 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 4 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 3 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 6 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 1 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |

</details>

---

### quidsup_notrack-annoyance

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 352 | Targets: 18 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 289 | 17.9% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 142 | 4.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 75 | 0.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 145 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 298 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 299 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 67 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 47 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 241 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 296 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 47 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 26 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |

</details>

---

### quidsup_notrack-malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 125 | Targets: 27 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 9 | 0.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 46 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 12 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 7 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 34 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 24 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 4 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 46 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 24 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 8 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 14 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 28 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 5 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 73 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 12 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 18 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 10 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 29 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 20 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 7 | 0.0% |

</details>

---

### quidsup_notrack-tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.2K | Targets: 55 | Unique: 0 | Conflicts: 47</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 577 | 16.2% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| WaLLy3K | blocklist | domain | 350 | 35 | 10.0% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 33 | 8.3% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 8 | 8.2% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| tranco | allowlist | domain_top | 500 | 34 | 6.8% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 1.2K | 6.6% |
| Adaway | blocklist | hostname | 6.5K | 433 | 6.6% |
| YousList | blocklist | hostname | 625 | 21 | 3.4% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1.3K | 3.4% |
| hufilter | blocklist | hostname | 92 | 3 | 3.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 913 | 2.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 10 | 2.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 325 | 2.2% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 2 | 2.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.7K | 1.8% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 12 | 1.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 6 | 1.6% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 1.1K | 1.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 190 | 1.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 10 | 1.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 990 | 1.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 1.2K | 1.3% |
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 1 | 1.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 2.3K | 1.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 2.1K | 1.0% |
| CF_Torrent_Trackers | blocklist | domain_url | 122 | 1 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 26 | 0.7% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 1.5K | 0.7% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 26 | 0.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 154 | 0.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| Torrent Trackers | blocklist | domain | 519 | 2 | 0.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 583 | 0.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 4 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 108 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 6 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 30 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 25 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 5 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 6 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 22 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 8 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 23 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 7 | 0.0% |

</details>

---

### RedDragonWebDesign_block-everything

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 699 | Targets: 1 | Unique: 698 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EasyList | blocklist | adguard | 73.9K | 1 | 0.0% |

</details>

---

### RPiList_specials-malware

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 872.5K | Targets: 17 | Unique: 620.5K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 3.2K | 3.2K | 99.5% |
| RPiList_specials-phishing | blocklist | adguard | 145.8K | 127.7K | 87.6% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 56.8K | 43.7% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 62.7K | 29.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 1.4K | 3.7% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 8 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 3 | 0.2% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 80 | 0.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 1 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 23 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 234 | 0.1% |
| EasyList | blocklist | adguard | 73.9K | 43 | 0.1% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 2 | 0.1% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 1 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.5K | 3 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 8 | 0.0% |

</details>

---

### RPiList_specials-phishing

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 145.8K | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 53.7K | 41.4% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 60.3K | 28.3% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 127.7K | 14.6% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 404 | 1.1% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 3.2K | 4 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 12 | 0.0% |
| EasyList | blocklist | adguard | 73.9K | 2 | 0.0% |

</details>

---

### Rutgers_DROP

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.6K | Targets: 23 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 314 | 97 | 30.9% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 153 | 7.9% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 145 | 7.4% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 1.1K | 6.4% |
| Greensnow | blocklist | ipv4 | 2.0K | 120 | 6.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 399 | 4.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 11 | 2.9% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 1.0K | 2.6% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 152 | 1.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 163 | 1.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 952 | 0.9% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 36 | 0.7% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 93 | 0.6% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 12 | 0.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 55 | 0.3% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 2 | 0.2% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 2 | 0.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 17 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 10 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 11 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 4 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 4 | 0.0% |

</details>

---

### ScriptzTeam_BadIPS

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.6K | Targets: 17 | Unique: 1.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 314 | 61 | 19.4% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 58 | 3.0% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 57 | 2.9% |
| Greensnow | blocklist | ipv4 | 2.0K | 17 | 0.9% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 118 | 0.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 12 | 0.7% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 58 | 0.4% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 88 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 20 | 0.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 129 | 0.1% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 1 | 0.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 8 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 19 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 4 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 8 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 5 | 0.0% |

</details>

---

### Sefinek_Known_Bots_IP

<details>
<summary>List Type: allowlist | Source Type: ipv4 | Total: 11.5K | Targets: 21 | Unique: 0 | Conflicts: 12.3K</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 11.5K | 100.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 11.5K | 100.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 16 | 24.2% |
| DoH_IP_list | blocklist | ipv4 | 731 | 22 | 3.0% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 280 | 1.7% |
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 33 | 1.6% |
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 33 | 1.4% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 91 | 0.6% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 28 | 0.6% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 51 | 0.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 34 | 0.3% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 40 | 0.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 4 | 0.2% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1 | 0.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 1 | 0.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 16 | 0.1% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 39 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 10 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 4 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 43 | 0.0% |

</details>

---

### Sentinel_Greylist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 10.0K | Targets: 27 | Unique: 0 | Conflicts: 34</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 399 | 24.5% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 929 | 18.1% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 54 | 17.2% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 5.4K | 13.6% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 2.2K | 13.4% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 50 | 13.1% |
| Greensnow | blocklist | ipv4 | 2.0K | 248 | 12.7% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 72 | 8.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 1.2K | 7.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 1.6K | 7.6% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 1.1K | 6.7% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1.0K | 6.7% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 6.6K | 6.2% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 725 | 5.2% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 51 | 2.6% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 48 | 2.4% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 233 | 1.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 11 | 1.1% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 2 | 1.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 9 | 0.7% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 95 | 0.5% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 34 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 34 | 0.3% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 4 | 0.2% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 2 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 44 | 0.0% |

</details>

---

### ShadowWhisperer's Dating List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.5K | Targets: 8 | Unique: 1.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist NSFW Small | blocklist | adguard | 18.3K | 26 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 17 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 6 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 10 | 0.0% |
| EasyList | blocklist | adguard | 73.9K | 2 | 0.0% |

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
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 26 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 16 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 6 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 11 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 31 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 14 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 10 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 17 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 20 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 4 | 0.0% |

</details>

---

### ShadowWhisperer_Allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 721 | Targets: 39 | Unique: 383 | Conflicts: 265</summary>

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
| WaLLy3K | blocklist | domain | 350 | 3 | 0.9% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 20 | 0.5% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 20 | 0.5% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 2 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 11 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 14 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 27 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 6 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 31 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 27 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 10 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 7 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 16 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 5 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Ads

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 31.9K | Targets: 55 | Unique: 0 | Conflicts: 20</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 487 | 30.1% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 983 | 27.5% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 161 | 22.6% |
| WaLLy3K | blocklist | domain | 350 | 54 | 15.4% |
| YousList | blocklist | hostname | 625 | 92 | 14.7% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 47 | 13.4% |
| hufilter | blocklist | hostname | 92 | 11 | 12.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 2.0K | 11.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 5.7K | 8.0% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 7 | 7.2% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 26 | 7.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 20 | 6.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 26 | 6.5% |
| Adaway | blocklist | hostname | 6.5K | 409 | 6.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 913 | 6.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 7 | 5.6% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2.0K | 5.3% |
| HaGeZi Pro | blocklist | domain | 240.0K | 10.8K | 4.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 8.1K | 4.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 8.1K | 3.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 8.1K | 3.8% |
| tranco | allowlist | domain_top | 500 | 19 | 3.8% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 365 | 2.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.8K | 2.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 2.0K | 2.1% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 4 | 1.0% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 3 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 15 | 0.4% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 15 | 0.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 56 | 0.3% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 173 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 134 | 0.2% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 12 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 150 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 22 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 206 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 18 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 15 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 10 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 70 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 12 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 7 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 3 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 14 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 297 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 43 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Adult

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 218.0K | Targets: 33 | Unique: 164.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 11.7K | 64.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 18.3K | 29.9% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 20.4K | 26.5% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 2 | 0.3% |
| HaGeZi Pro | blocklist | domain | 240.0K | 612 | 0.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 118 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 260 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 459 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 78 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 73 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 104 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 203 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 300 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 52 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 15 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 10 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 24 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 185 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 222 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 28 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 19 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 4 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 4 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 143 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 5 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 53 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 2 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 27.2K | Targets: 45 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 46 | 36.8% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 41 | 5.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 6.5K | 5.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 3.3K | 4.7% |
| HaGeZi Pro | blocklist | domain | 240.0K | 8.4K | 3.5% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 6.3K | 3.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 509 | 2.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.6K | 1.8% |
| YousList | blocklist | hostname | 625 | 11 | 1.8% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 3.2K | 1.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 48 | 1.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 4 | 1.1% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 154 | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 67 | 0.5% |
| Spam404 | blocklist | domain | 8.1K | 30 | 0.4% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 166 | 0.4% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 33 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 240 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 127 | 0.2% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 1 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 14 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 11 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 169 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 22 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.5K | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 57 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 10 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 429 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 514 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 114 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 34 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 6 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 8 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 4 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 197 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 29 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 7 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 17 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Scam

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.2K | Targets: 29 | Unique: 3.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 897 | 0.9% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 25 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 14 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 692 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 133 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 142 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 23 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 136 | 0.1% |
| phishing_army | blocklist | domain | 146.2K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 4 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 12 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 10 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 7 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 10 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 6 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 92 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 12 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 14 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3 | 0.0% |

</details>

---

### ShadowWhisperer_UrlShortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.0K | Targets: 28 | Unique: 1.2K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4.1K | 90.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 128 | 25.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 16 | 3.8% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 2 | 1.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 58 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 17 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 94 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 13 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 16 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 5 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 25 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 9 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 118 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 26 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 7 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 9 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 9 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 90 | 0.0% |

</details>

---

### Sinfonietta_Adult

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 61.2K | Targets: 44 | Unique: 0 | Conflicts: 3</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Porn | blocklist | hostname | 76.9K | 61.2K | 79.6% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 5.4K | 29.4% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 18.3K | 8.4% |
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 2 | 2.4% |
| YousList | blocklist | hostname | 625 | 11 | 1.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 63 | 1.8% |
| Torrent Trackers | blocklist | domain | 519 | 9 | 1.7% |
| CF_Torrent_Trackers | blocklist | domain_url | 122 | 2 | 1.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 876 | 1.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 14 | 1.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 122 | 0.9% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 140 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 613 | 0.6% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 134 | 0.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 212 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 563 | 0.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 380 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 13 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 14 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 559 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 79 | 0.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 272 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 1 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 85 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 10 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 29 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 22 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 19 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 11 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 47 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 41 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 11 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 7 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 33 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 13 | 0.0% |

</details>

---

### Sinfonietta_Gambling

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 2.7K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 2.7K | 2.8% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 146 | 0.4% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1.1K | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 18 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 25 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 2 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 9 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 2 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |

</details>

---

### Sinfonietta_Social

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.8K | Targets: 33 | Unique: 0 | Conflicts: 91</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 3.8K | 100.0% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| tranco | allowlist | domain_top | 500 | 27 | 5.4% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 20 | 2.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 30 | 1.8% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 12 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 14 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 26 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 42 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 30 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 62 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 15 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 77 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 36 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 17 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 38 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 32 | 0.0% |

</details>

---

### Spam404

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 8.1K | Targets: 31 | Unique: 4.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 1.5K | 0.7% |
| HaGeZi Pro | blocklist | domain | 240.0K | 1.2K | 0.5% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 14 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 20 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 30 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 51 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 105 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 5 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 45 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 11 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 21 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 4 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 17 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 6 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 16 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 7 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 99 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 21 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 19 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |

</details>

---

### spamhaus_drop

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 1.8K | Targets: 2 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | cidr_ipv4 | 1.8K | 1.8K | 99.1% |
| Firehol_level1 | blocklist | cidr_ipv4 | 4.6K | 1.6K | 34.3% |

</details>

---

### Stamparm_Blackbook

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 18.1K | Targets: 27 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 2.4K | 47.8% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 17.6K | 7.4% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 5.0K | 0.7% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 3 | 0.6% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 5.0K | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 244 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 143 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 390 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 260 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 44 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 4 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 3 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 17 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 17 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 115 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 20 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 1 | 0.0% |

</details>

---

### StevenBlack_Fake_Gambling

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 95.2K | Targets: 68 | Unique: 0 | Conflicts: 75</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2.7K | 100.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3.6K | 99.9% |
| Adaway | blocklist | hostname | 6.5K | 6.5K | 99.7% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 13.0K | 99.3% |
| kadantiscam | blocklist | domain | 49.2K | 43.6K | 88.5% |
| local_domain_blocklist | blocklist | domain | 7 | 6 | 85.7% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 7.6K | 42.6% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 145 | 41.2% |
| YousList | blocklist | hostname | 625 | 241 | 38.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 20.7K | 27.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 396 | 24.5% |
| WaLLy3K | blocklist | domain | 350 | 84 | 24.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 53 | 18.0% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 70 | 17.5% |
| quidsup_notrack-malware | blocklist | domain | 125 | 20 | 16.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 897 | 14.5% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| phishing_army | blocklist | domain | 146.2K | 20.7K | 14.2% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 46 | 12.4% |
| hufilter | blocklist | hostname | 92 | 11 | 12.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 12.8K | 9.9% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 9 | 9.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 19.7K | 9.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.2K | 8.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 13.2K | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2.0K | 6.2% |
| tranco | allowlist | domain_top | 500 | 31 | 6.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 13.5K | 5.6% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 3.5K | 4.9% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 33 | 4.6% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 31 | 4.3% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 16 | 4.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1.6K | 4.2% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 356 | 2.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 5.0K | 2.3% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 613 | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 2 | 1.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 240 | 0.9% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 701 | 0.9% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 32 | 0.8% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 116 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 32 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 11 | 0.7% |
| Spam404 | blocklist | domain | 8.1K | 51 | 0.6% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1.3K | 0.5% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 3.6K | 0.5% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 40 | 0.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 4 | 0.3% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 15 | 0.3% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 809 | 0.3% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 284 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 14 | 0.2% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 1.0K | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 32 | 0.2% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.3K | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 74 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 20 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 7 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 226 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 179 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 104 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 5 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 9 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |

</details>

---

### StevenBlack_Porn

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 76.9K | Targets: 47 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 61.2K | 100.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 5.9K | 32.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 20.4K | 9.3% |
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 2 | 2.4% |
| hufilter | blocklist | hostname | 92 | 2 | 2.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 71 | 2.0% |
| YousList | blocklist | hostname | 625 | 12 | 1.9% |
| Torrent Trackers | blocklist | domain | 519 | 9 | 1.7% |
| CF_Torrent_Trackers | blocklist | domain_url | 122 | 2 | 1.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 958 | 1.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 16 | 1.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 133 | 1.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 156 | 0.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 701 | 0.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 173 | 0.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 253 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 669 | 0.3% |
| HaGeZi Pro | blocklist | domain | 240.0K | 666 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 96 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 339 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 14 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 25 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 443 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 16 | 0.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 34 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 1 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 113 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 10 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 50 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 13 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 14 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 50 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 8 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 14 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 42 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 39 | 0.0% |

</details>

---

### StevenBlack_Social

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.8K | Targets: 33 | Unique: 0 | Conflicts: 91</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Social | blocklist | hostname | 3.8K | 3.8K | 100.0% |
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| tranco | allowlist | domain_top | 500 | 27 | 5.4% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 20 | 2.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 30 | 1.8% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 12 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 14 | 0.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 26 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 42 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 77 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 32 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 62 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 36 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 17 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 38 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 30 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 15 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 2 | 0.0% |

</details>

---

### ThreatFox_Hostfile

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 26.7K | Targets: 25 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 150 | 28.5% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 5.8K | 5.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 13.6K | 2.4% |
| quidsup_notrack-malware | blocklist | domain | 125 | 2 | 1.6% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 472 | 1.3% |
| OpenPhish_Feed | blocklist | domain_http_url | 193 | 2 | 1.0% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 4 | 0.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 476 | 0.4% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 13 | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 2.3K | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 4.8K | 0.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 463 | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 576 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.0K | 140 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 116 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 17 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 7 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 21 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 29 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 9 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 3 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 5 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |

</details>

---

### ThreatView_Domain_High-Confidence

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 564.6K | Targets: 48 | Unique: 104.9K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 13.6K | 51.1% |
| URLHaus (Abuse.ch) | blocklist | hostname | 527 | 202 | 38.3% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 32.6K | 28.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 273.4K | 18.6% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 114.6K | 17.2% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 5.5K | 14.5% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 442 | 8.9% |
| quidsup_notrack-malware | blocklist | domain | 125 | 8 | 6.4% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 6.3K | 2.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 3.0K | 2.3% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 390 | 2.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 2.1K | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 4 | 0.8% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 5 | 0.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 197 | 0.7% |
| HaGeZi Pro | blocklist | domain | 240.0K | 1.8K | 0.7% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 83 | 0.6% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 2.4K | 0.5% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 25 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 743 | 0.4% |
| phishing_army | blocklist | domain | 146.2K | 429 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 36 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 40 | 0.3% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 15 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 23 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 226 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 10 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 146 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 6 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 63 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 43 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 50 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 668 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 41 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 258 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 17 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 143 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 12 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 6 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 26 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 2 | 0.0% |

</details>

---

### ThreatView_IP_HighConfidence

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 15.4K | Targets: 27 | Unique: 0 | Conflicts: 91</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4 | 16.6K | 5.7K | 34.3% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 290 | 32.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 4.0K | 26.8% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 2.8K | 20.5% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 278 | 14.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 274 | 13.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 47 | 12.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 1.2K | 11.9% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 4.1K | 10.5% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 532 | 10.4% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 163 | 10.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 2.0K | 9.8% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 28 | 8.9% |
| Greensnow | blocklist | ipv4 | 2.0K | 165 | 8.4% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 6.2K | 5.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 910 | 5.7% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 18 | 1.4% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 2 | 1.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 91 | 0.8% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 91 | 0.8% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 20 | 0.8% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 5 | 0.5% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 11 | 0.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 43 | 0.2% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 36 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 141 | 0.1% |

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
<summary>List Type: blocklist | Source Type: domain | Total: 519 | Targets: 9 | Unique: 313 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| pexcn Torrent Trackers | blocklist | domain_url | 85 | 77 | 90.6% |
| CF_Torrent_Trackers | blocklist | domain_url | 122 | 105 | 86.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 9 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 1 | 0.0% |

</details>

---

### tranco

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 500 | Targets: 43 | Unique: 0 | Conflicts: 518</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_mac | allowlist | domain | 11 | 2 | 18.2% |
| local_ai_blocklist | blocklist | domain | 24 | 4 | 16.7% |
| local_ai_allowlist | allowlist | domain | 24 | 4 | 16.7% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 120 | 7.2% |
| local_source_domain_allowlist | allowlist | domain | 42 | 2 | 4.8% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 3 | 3.1% |
| hufilter | blocklist | hostname | 92 | 2 | 2.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 10 | 1.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 6 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 6 | 1.2% |
| WaLLy3K | blocklist | domain | 350 | 4 | 1.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 3 | 1.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 28 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 27 | 0.7% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 27 | 0.7% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| YousList | blocklist | hostname | 625 | 2 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 19 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 81 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 35 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 34 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 6 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 19 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.7K | 1 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 10 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 2 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 1 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 14 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 26 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 31 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 33 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 11 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 4 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 33 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 34 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 6 | 0.0% |

</details>

---

### Ukrainian Ad Filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.5K | Targets: 8 | Unique: 1.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EasyList | blocklist | adguard | 73.9K | 49 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 129.7K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 35 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 26 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 11 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 872.5K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 30 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.5K | 3 | 0.0% |

</details>

---

### Ukrainian Privacy Filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 368 | Targets: 11 | Unique: 27 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 5 | 0.4% |
| Easy Privacy | blocklist | adguard | 56.5K | 164 | 0.3% |
| Easy Privacy | allowlist | adguard | 866 | 1 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 42 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 53 | 0.0% |
| EasyList | blocklist | adguard | 73.9K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 64 | 0.0% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 1 | 0.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 7 | 0.0% |

</details>

---

### URLHaus (Abuse.ch)

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 527 | Targets: 17 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 150 | 0.6% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 311 | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 435 | 0.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 452 | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 211 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 51 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 49 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 2 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 3 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 119 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 8 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 202 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 43 | 0.0% |

</details>

---

### URLHaus_Text

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 495.7K | Targets: 1 | Unique: 495.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | adguard_http_url | 101 | 5 | 5.0% |

</details>

---

### URLHaus_Text

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 19.1K | Targets: 25 | Unique: 14.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 3.1K | 7.8% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 3 | 6.5% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 233 | 2.3% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 3 | 1.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 4 | 1.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 159 | 0.8% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 36 | 0.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 9 | 0.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 482 | 0.5% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 8 | 0.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 3 | 0.3% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 40 | 0.3% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 65 | 0.3% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 2 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 476 | 0.2% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 34 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 12 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 36 | 0.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 3 | 0.2% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 2 | 0.2% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 28 | 0.2% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 39 | 0.2% |
| Greensnow | blocklist | ipv4 | 2.0K | 2 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |

</details>

---

### USOM-Blocklists-ips

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 19.8K | Targets: 35 | Unique: 9.8K | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 5 | 10.9% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 288 | 5.6% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 50 | 3.8% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 7.9K | 3.0% |
| BlockListDE_Strong | blocklist | ipv4 | 314 | 9 | 2.9% |
| Firehol_GPF_Comics | blocklist | ipv4 | 974 | 23 | 2.4% |
| BlockListDE_Brute | blocklist | ipv4 | 899 | 13 | 1.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.0K | 95 | 1.0% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 351 | 0.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 382 | 3 | 0.8% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 41 | 0.8% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 159 | 0.8% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 2.0K | 13 | 0.7% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 14 | 0.7% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 3 | 0.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 127 | 0.6% |
| Firehol_Botscout_1d | blocklist | ipv4 | 174 | 1 | 0.6% |
| Rutgers_DROP | blocklist | ipv4 | 1.6K | 10 | 0.6% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 72 | 0.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 529 | 0.5% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 67 | 0.5% |
| Firehol_level2 | blocklist | ipv4 | 16.6K | 59 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| Greensnow | blocklist | ipv4 | 2.0K | 8 | 0.4% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 8 | 0.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 15.4K | 43 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 47 | 0.3% |
| HaGeZi_DoH | blocklist | ipv4 | 2.1K | 5 | 0.2% |
| DoH_IP_blocklists | blocklist | ipv4 | 2.4K | 5 | 0.2% |
| Public_DNS4 | blocklist | ipv4 | 5.1K | 3 | 0.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 3 | 0.1% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.6K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 4 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 4 | 0.0% |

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
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 3.8K | 0.6% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 4.0K | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 105 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 442 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 82 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 26.7K | 13 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 11 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 98 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 166 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 14 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |

</details>

---

### Viriback_Dump

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.2K | Targets: 10 | Unique: 387 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 3 | 6.5% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 4.5K | 1.7% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 288 | 1.5% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 12 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.5K | 8 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 5 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 15.8K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 13.8K | 3 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 13 | 0.0% |

</details>

---

### VXVault_URLList

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 101 | Targets: 1 | Unique: 96 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus_Text | blocklist | adguard_http_url | 495.7K | 5 | 0.0% |

</details>

---

### VXVault_URLList

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 46 | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 13.8K | 46 | 0.3% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.2K | 3 | 0.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 1 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 19.1K | 3 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 5 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 39.5K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 23 | 0.0% |

</details>

---

### WaLLy3K

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 350 | Targets: 31 | Unique: 0 | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| YousList | blocklist | hostname | 625 | 9 | 1.4% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| Adaway | blocklist | hostname | 6.5K | 54 | 0.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 2 | 0.7% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 83 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 18 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 3 | 0.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 1 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 20 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 35 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 54 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 118 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 171 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 123 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 19 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 84 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 81 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 12 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 36 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 7 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 17 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 2 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |

</details>

---

### Warui_Adhosts

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 75.8K | Targets: 65 | Unique: 0 | Conflicts: 89</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Adaway | blocklist | hostname | 6.5K | 6.4K | 97.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.6K | 72.9% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| YousList | blocklist | hostname | 625 | 231 | 37.0% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 6.2K | 34.6% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 2 | 28.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3.6K | 27.6% |
| WaLLy3K | blocklist | domain | 350 | 81 | 23.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 20.7K | 21.7% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 67 | 19.0% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 60 | 16.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 45 | 15.3% |
| hufilter | blocklist | hostname | 92 | 14 | 15.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 186 | 11.5% |
| quidsup_notrack-malware | blocklist | domain | 125 | 14 | 11.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 44 | 11.0% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 9 | 9.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 15.1K | 7.1% |
| tranco | allowlist | domain_top | 500 | 33 | 6.6% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 990 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1.8K | 5.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 10.8K | 5.3% |
| HaGeZi Pro | blocklist | domain | 240.0K | 11.3K | 4.7% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 3.0K | 4.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 27 | 3.7% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 1.4K | 3.7% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 25 | 3.5% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 8 | 2.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 25 | 1.5% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 3.2K | 1.5% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 876 | 1.4% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 958 | 1.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 41 | 1.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 41 | 1.1% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 133 | 0.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 127 | 0.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 490 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| Spam404 | blocklist | domain | 8.1K | 21 | 0.3% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 7 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 22 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.1K | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 358 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 75 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 17 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 15 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 33 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 62 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 192 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 765.2K | 24 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 9 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 42 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 52 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 26 | 0.0% |

</details>

---

### YousList

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 625 | Targets: 32 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| WaLLy3K | blocklist | domain | 350 | 9 | 2.6% |
| Adaway | blocklist | hostname | 6.5K | 111 | 1.7% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 197 | 1.1% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 3 | 0.8% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 108 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 26 | 0.7% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 231 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 92 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 241 | 0.3% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 2 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 419 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 245 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 152 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.0K | 200 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 21 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 42 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 83 | 0.1% |
| kadantiscam | blocklist | domain | 49.2K | 1 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 5 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 12 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 7 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 11 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 13 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 5 | 0.0% |

</details>

---

### YousList-AdGuard

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 7.4K | Targets: 7 | Unique: 7.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| OISD Blocklist Small | blocklist | adguard | 70.9K | 20 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.7K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 213.8K | 39 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.5K | 10 | 0.0% |
| EasyList | blocklist | adguard | 73.9K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 212.8K | 62 | 0.0% |

</details>

---

### youtube_GoodbyeAds

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 97.6K | Targets: 22 | Unique: 97.2K | Conflicts: 10</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| WaLLy3K | blocklist | domain | 350 | 7 | 2.0% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 3 | 1.0% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| YousList | blocklist | hostname | 625 | 5 | 0.8% |
| Adaway | blocklist | hostname | 6.5K | 28 | 0.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 50 | 0.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 52 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 4 | 0.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 74 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 75 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 39 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 8 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 9 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 45 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.0K | 39 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 7 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |

</details>

---

### Yoyo Adservers-Hosts

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.6K | Targets: 59 | Unique: 0 | Conflicts: 41</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 142 | 40.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 390 | 24.1% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| bigdargon_hostsVN | blocklist | hostname | 17.9K | 2.0K | 11.2% |
| hkamran80_smarttv | blocklist | domain | 294 | 23 | 7.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 9 | 7.2% |
| tranco | allowlist | domain_top | 500 | 28 | 5.6% |
| WaLLy3K | blocklist | domain | 350 | 18 | 5.1% |
| hufilter | blocklist | hostname | 92 | 4 | 4.3% |
| YousList | blocklist | hostname | 625 | 26 | 4.2% |
| Adaway | blocklist | hostname | 6.5K | 269 | 4.1% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 4 | 4.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 577 | 3.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 95.2K | 3.6K | 3.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2.6K | 3.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 426 | 3.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 983 | 3.1% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 11 | 2.8% |
| OISD Blocklist Small | blocklist | domain_adguard | 70.9K | 1.6K | 2.3% |
| ph00lt0_blocklist | blocklist | domain | 37.7K | 701 | 1.9% |
| AdGuard Base filter | blocklist | domain_adguard | 712 | 13 | 1.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 11 | 1.5% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 373 | 5 | 1.3% |
| HaGeZi Pro | blocklist | domain | 240.0K | 2.9K | 1.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.4K | 1.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 212.8K | 2.4K | 1.1% |
| HaGeZi Amazon Tracker | blocklist | domain | 372 | 4 | 1.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 213.0K | 1.6K | 0.8% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 3 | 0.7% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 14 | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 14 | 0.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 48 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 20 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.9K | 71 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 63 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 307.3K | 28 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 41.0K | 8 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 11 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| phishing_army | blocklist | domain | 146.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 5 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 8 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 665.9K | 3 | 0.0% |
| kadantiscam | blocklist | domain | 49.2K | 9 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.6K | 11 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 18.3K | 8 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 129.7K | 57 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 25 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 115.7K | 5 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.0K | 1 | 0.0% |

</details>

---

### Yoyo AdServers-IPList

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 8.6K | Targets: 2 | Unique: 8.6K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 45 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.8K | 1 | 0.0% |

</details>

---

## About

This overlap analysis is automatically generated by the [DNS Toolkit](https://github.com/phani-kb/dns-toolkit) to help understand relationships between different DNS sources.

**Note:** Per-source percentages are computed as (overlap_count / source_total_count) × 100. In `Overlap with Other Sources` table the displayed Overlap % is computed relative to the target (overlap_count / target_total_count) × 100.

