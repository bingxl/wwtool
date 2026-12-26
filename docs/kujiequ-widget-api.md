## 鸣潮小组件返回值

> 3.4 版本（2026-06）接口变动：新增 `newTowerData`（终焉矩阵-奇点扩张）、
> `weeklyFrameData`（周度游历）、`activityData`（活动横幅）、`downloadUrl`；
> 单项新增 `status` 与 `timePreDesc`。「千道门扉的异想」的奖励并入「周度游历」，
> `weeklyRougeData` 仍返回但进度已由 `weeklyFrameData` 表示。

```json
{
    "code": 200,
    "msg": "请求成功",
    "data": {
        "gameId": 3,
        "userId": 10000000,
        "serverTime": 1794138767,
        "serverId": "76402e5b20be2c39f095a152090afddc",
        "serverName": "鸣潮",
        "signInUrl": null,
        "signInTxt": "已完成签到",
        "hasSignIn": true,
        "roleId": "125020135",
        "roleName": "bing",
        "energyData": {
            "name": "结晶波片",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/energy.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 70,
            "total": 240,
            "refreshTimeStamp": 1794199889,
            "timePreDesc": null,
            "expireTimeStamp": 0
        },
        "livenessData": {
            "name": "活跃度",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/liveness.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 100,
            "total": 100,
            "refreshTimeStamp": 0,
            "timePreDesc": null,
            "expireTimeStamp": 0
        },
        "battlePassData": [
            {
                "name": "电台等级",
                "img": null,
                "key": null,
                "value": null,
                "status": 0,
                "cur": 70,
                "total": 0,
                "refreshTimeStamp": 0,
                "timePreDesc": null,
                "expireTimeStamp": 0
            },
            {
                "name": "本周经验",
                "img": null,
                "key": null,
                "value": null,
                "status": 0,
                "cur": 0,
                "total": 12000,
                "refreshTimeStamp": 0,
                "timePreDesc": null,
                "expireTimeStamp": 0
            }
        ],
        "storeEnergyData": {
            "name": "结晶单质",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/storeEnergy.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 193,
            "total": 480,
            "refreshTimeStamp": 0,
            "timePreDesc": null,
            "expireTimeStamp": 0
        },
        "towerData": {
            "name": "逆境深塔·深境区",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/tower.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 36,
            "total": 36,
            "refreshTimeStamp": 1794168000,
            "timePreDesc": "深境区",
            "expireTimeStamp": 0
        },
        "slashTowerData": {
            "name": "冥歌海墟·再生-湍渊",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/slashTower.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 3,
            "total": 3,
            "refreshTimeStamp": 1795377600,
            "timePreDesc": "再生海域",
            "expireTimeStamp": 0
        },
        "weeklyData": {
            "name": "战歌重奏",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/weekly.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 0,
            "total": 3,
            "refreshTimeStamp": 0,
            "timePreDesc": null,
            "expireTimeStamp": 0
        },
        "weeklyRougeData": {
            "name": "千道门扉的异想",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/weekly.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 0,
            "total": 6000,
            "refreshTimeStamp": 0,
            "timePreDesc": null,
            "expireTimeStamp": 0
        },
        "newTowerData": {
            "name": "终焉矩阵-奇点扩张",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/newTower.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 40490,
            "total": 0,
            "refreshTimeStamp": 1794427200,
            "timePreDesc": "剩余时间",
            "expireTimeStamp": 0
        },
        "weeklyFrameData": {
            "name": "周度游历",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/weeklyFrame.png",
            "key": null,
            "value": null,
            "status": 0,
            "cur": 6000,
            "total": 6000,
            "refreshTimeStamp": 0,
            "timePreDesc": null,
            "expireTimeStamp": 0
        },
        "activityData": {
            "enabled": true,
            "closeTxt": null,
            "title": "余心所向九死未悔",
            "bgImg": "https://web-static.kurobbs.com/adminConfig/198/kachi_image/1792633940635.png",
            "iosImg": "https://web-static.kurobbs.com/adminConfig/198/iOSimg/1792634170002.png",
            "endTime": 1794369599,
            "coreRewards": [
                {
                    "name": "凭栏听雨之礼",
                    "img": "https://web-static.kurobbs.com/gamerdata/widget/game3/defaultCoreReward.png",
                    "key": null,
                    "value": null,
                    "status": 0,
                    "cur": 0,
                    "total": 0,
                    "refreshTimeStamp": 1794340799,
                    "timePreDesc": null,
                    "expireTimeStamp": 0
                },
                {
                    "name": "踏潮探历·玄方地界",
                    "img": "https://web-static.kurobbs.com/adminConfig/194/icon/1779348214023.png",
                    "key": null,
                    "value": null,
                    "status": 0,
                    "cur": 0,
                    "total": 0,
                    "refreshTimeStamp": 1794340799,
                    "timePreDesc": null,
                    "expireTimeStamp": 0
                }
            ],
            "bigCard": "#4B393E",
            "text": "#FFFFFF",
            "smallCard": "#85656E",
            "border": "#FFFFFF",
            "label": "#4B393E"
        },
        "downloadUrl": "https://mc.kurogames.com/main"
    },
    "success": true
}
```


## 站双小组件返回值
```json
{
    "code": 200,
    "msg": "请求成功",
    "data": {
        "gameId": 2,
        "userId": 10000000,
        "serverTime": 1761002100,
        "serverId": "1000",
        "serverName": "星火服",
        "signInUrl": null,
        "signInTxt": "已领取每日补给",
        "hasSignIn": true,
        "roleId": "48052459",
        "roleName": "bing",
        "actionData": {
            "name": "血清",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game2/actionIcon.png",
            "key": null,
            "refreshTimeStamp": 1761026588,
            "timePreDesc": null,
            "expireTimeStamp": 1761166800,
            "value": "171/240",
            "status": 0,
            "cur": 171,
            "total": 240
        },
        "dormData": {
            "name": "委托情况",
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game2/dormIcon.png",
            "key": null,
            "refreshTimeStamp": 0,
            "timePreDesc": null,
            "expireTimeStamp": 0,
            "value": null,
            "status": 0,
            "cur": 8,
            "total": 8
        },
        "activeData": {
            "name": null,
            "img": "https://web-static.kurobbs.com/gamerdata/widget/game2/activeIcon.png",
            "key": "每日活跃",
            "refreshTimeStamp": 0,
            "timePreDesc": null,
            "expireTimeStamp": 0,
            "value": "0/100",
            "status": 0,
            "cur": 0,
            "total": 100
        },
        "bossData": [
            {
                "name": "幻痛囚笼",
                "img": "https://web-static.kurobbs.com/gamerdata/widget/game2/bossIcon.png",
                "key": "黑卡",
                "refreshTimeStamp": 0,
                "timePreDesc": null,
                "expireTimeStamp": 0,
                "value": "未 选区",
                "status": 2,
                "cur": 0,
                "total": 0
            },
            {
                "name": "历战映射",
                "img": "https://web-static.kurobbs.com/gamerdata/widget/game2/transfiniteIcon.png",
                "key": "算符",
                "refreshTimeStamp": 1761188400,
                "timePreDesc": null,
                "expireTimeStamp": 0,
                "value": "0/1500",
                "status": 0,
                "cur": 0,
                "total": 1500
            },
            {
                "name": "纷争战区",
                "img": "https://web-static.kurobbs.com/gamerdata/widget/game2/arenaIcon.png",
                "key": "黑卡",
                "refreshTimeStamp": 1761472800,
                "timePreDesc": null,
                "expireTimeStamp": 0,
                "value": "0/600",
                "status": 0,
                "cur": 0,
                "total": 600
            },
            {
                "name": "诺曼矿区",
                "img": "https://web-static.kurobbs.com/gamerdata/widget/game2/strongHoldIcon.png",
                "key": "关卡",
                "refreshTimeStamp": 1761791400,
                "timePreDesc": null,
                "expireTimeStamp": 0,
                "value": "12/18",
                "status": 0,
                "cur": 12,
                "total": 18
            }
        ],
        "actionRecoverSwitch": false
    },
    "success": true
}
```

