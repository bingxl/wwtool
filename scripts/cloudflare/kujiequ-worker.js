// kujiequ_worker.js

// 库街区 API 配置
const KujiequHost = "https://api.kurobbs.com";
const Apis = {
    host: KujiequHost,
    sign: KujiequHost + "/encourage/signIn/v2",
    findRoles: KujiequHost + "/user/role/findRoleList",
    bbsSign: KujiequHost + "/user/signIn",
    // ... 其他 API 地址如果需要也可以添加
};

// 游戏常量
const GAME_IDS = [2, 3];
const GAME_NAMES = {
    2: "战双", // Punishing: Gray Raven
    3: "鸣潮", // Wuthering Waves
};

// 默认请求头
function defaultHeader() {
    return {
        "ip": "192.168.100.133",
        "version": "2.2.5",
        "versioncode": "2250",
        "distinct_id": "da0b5c51-4627-4ea6-8c54-7ddce5cb6c31",
        "model": "Redmi K30",
        "user-agent": "okhttp/3.11.0",
    };
}

// 辅助函数：模拟 Go 的 map.Insert 逻辑合并 headers
function mergeHeaders(base, overrides) {
    const merged = { ...base };
    for (const key in overrides) {
        if (overrides[key] !== undefined) {
            merged[key] = overrides[key];
        }
    }
    return merged;
}

// 角色信息结构 (简化)
class RoleInfo {
    constructor(data) {
        this.RoleId = data.roleId || '';
        this.ServerId = data.serverId || '';
        this.GameId = data.gameId || 0;
        this.UserId = data.userId || '';
        this.RoleName = data.roleName || '';
        this.Token = ''; // 后续赋值
    }

    isValid() {
        return this.RoleId && this.ServerId && this.GameId && this.UserId;
    }
}

// 库街区类 (KujieQu)
class KujieQu {
    constructor(token, devcode, customHeaders = {}) {
        this.token = token;
        this.devcode = devcode;
        this.headers = this.setHeaders(customHeaders);
    }

    setHeaders(customHeaders) {
        const defaultH = defaultHeader();
        // 确保 devcode 在 headers 中
        defaultH["devcode"] = this.devcode;
        return mergeHeaders(defaultH, customHeaders);
    }

    // 通用 POST 请求函数，使用 Fetch API
    async post(url, headers, body) {
        const res = await fetch(url, {
            method: 'POST',
            headers: headers,
            body: body,
        });

        if (!res.ok) {
            throw new Error(`HTTP Error! Status: ${res.status}`);
        }
        return res.json();
    }

    // 查找当前 token 下 gameId 绑定的角色
    async findRole(gameId) {
        const url = Apis["findRoles"];
        const headers = {
            "token": this.token,
            "osversion": "Android",
            "devcode": this.devcode,
            "countrycode": "CN",
            "ip": this.headers["ip"],
            "model": this.headers["model"],
            "source": "android",
            "lang": "zh-Hans",
            "version": this.headers["version"],
            "versioncode": this.headers["versioncode"],
            "content-type": "application/x-www-form-urlencoded; charset=utf-8",
            "accept-encoding": "gzip",
            "user-agent": this.headers["user-agent"],
        };

        const body = `gameId=${gameId}`;

        try {
            const resBody = await this.post(url, headers, body);

            if (resBody.success && resBody.data) {
                let roles = [];
                for (const item of resBody.data) {
                    const role = new RoleInfo(item);
                    role.Token = this.token; // Go 代码中的赋值
                    if (role.isValid()) {
                        roles.push(role);
                    }
                }
                return roles;
            } else {
                return []; // 查找失败或无角色返回空数组
            }
        } catch (error) {
            console.error(`FindRole for GameId ${gameId} failed:`, error.message);
            return []; // 出现网络错误时返回空数组
        }
    }

    // 查找所有角色信息
    async findAllRoles() {
        let allRoles = [];
        for (const gameId of GAME_IDS) {
            const roles = await this.findRole(gameId);
            allRoles.push(...roles);
        }
        // 在 Workers 环境中，我们通常不实现全局缓存 (GetGlobalRoles/AddGlobalRoles)，
        // 而是每次都重新获取，以简化状态管理。
        return allRoles;
    }

    // 角色签到
    async sign(role) {
        if (!role.isValid()) {
            return `角色信息不完整: ${JSON.stringify(role)}`;
        }

        const reqUrl = Apis["sign"];
        const now = new Date();
        const reqMonth = String(now.getMonth() + 1).padStart(2, '0'); // 月份从 0 开始，需 +1

        const headers = {
            "token": this.token,
            "source": "android",
            "content-type": "application/x-www-form-urlencoded",
            // 使用 Go 代码中更详细的签名 headers
            "sec-ch-ua": "\"Not)A;Brand\";v=\"99\", \"Android WebView\";v=\"127\", \"Chromium\";v=\"127\"",
            "sec-ch-ua-mobile": "?1",
            "user-agent": "Mozilla/5.0 (Linux; Android 12; Redmi k30 Build/UKQ1.210908.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/129.0.6668.100 Mobile Safari/537.36 Kuro/2.2.5 KuroGameBox/2.2.5",
            "devcode": this.devcode, // 确保 devcode 正确传入
            "sec-ch-ua-platform": "\"Android\"",
            "origin": "https://web-static.kurobbs.com",
            "x-requested-with": "com.kurogame.kjq",
            "accept-language": "zh-CN,zh;q=0.9,en-US;q=0.8,en;q=0.7",
        };

        const payload = new URLSearchParams({
            roleId: role.RoleId,
            serverId: role.ServerId,
            gameId: String(role.GameId),
            userId: role.UserId,
            reqMonth: reqMonth,
        }).toString();

        try {
            const resBody = await this.post(reqUrl, headers, payload);
            // 假设 Go 代码中的 KujieQuResponse 有 Msg 字段
            return resBody.msg || `签到请求成功，但Msg字段缺失: ${JSON.stringify(resBody)}`;
        } catch (error) {
            return `角色签到失败: ${error.message}`;
        }
    }

    // 库街区社区签到
    async bbsSign() {
        const api = Apis["bbsSign"];
        const headers = {
            "token": this.token,
            "osversion": "Android",
            "devcode": this.devcode,
            "distinct_id": this.headers["distinct_id"],
            "countrycode": "CN",
            "ip": this.headers["ip"],
            "model": this.headers["model"],
            "source": "android",
            "lang": "zh-Hans",
            "version": this.headers["version"],
            "versioncode": this.headers["versioncode"],
            "content-type": "application/x-www-form-urlencoded",
            "user-agent": this.headers["user-agent"],
        };

        const body = "gameId=2"; // Go 代码中硬编码 gameId=2

        try {
            const resBody = await this.post(api, headers, body);
            return resBody.msg || `社区签到成功，但Msg字段缺失: ${JSON.stringify(resBody)}`;
        } catch (error) {
            return `社区签到失败: ${error.message}`;
        }
    }
}

// 模拟 Go 代码中的 Token 结构 (用于从环境变量中解析)
// const Token = { Token: string, Devcode: string }

// 开始获取所有角色信息并签到
async function StartSign(tokens, headers) {
    if (!tokens || tokens.length === 0) {
        return "没有获取到任何token";
    }

    let ret = "";
    for (const tokenData of tokens) {
        const k = new KujieQu(tokenData.Token, tokenData.Devcode, headers);

        let roles;
        try {
            roles = await k.findAllRoles();
        } catch (e) {
            ret += `Token ${tokenData.Token.substring(0, 8)}... 获取角色信息失败: ${e.message}\n`;
            continue;
        }

        if (roles.length === 0) {
            ret += `Token ${tokenData.Token.substring(0, 8)}... 未找到有效角色。\n`;
        }

        for (const role of roles) {
            // console.log(`-------开始签到: ${GAME_NAMES[role.GameId]} - ${role.RoleName}`);
            const r = await k.sign(role);
            const info = `${GAME_NAMES[role.GameId] || '未知游戏'}:${role.RoleName} => ${r}`;
            ret += info + "\n";
            // Workers 环境中不需要 time.Sleep(time.Millisecond)
        }

        // console.log("-------开始库街区签到");
        const bbsResult = await k.bbsSign();
        ret += "库街区签到结果:" + bbsResult + "\n";

        // Workers 环境中不需要 time.Sleep(time.Millisecond * 1)
    }
    return ret;
}

// Cloudflare Worker 入口
// 约定环境变量：
// 1. `KUJIEQU_TOKENS`: JSON 字符串数组，包含 { "Token": "...", "Devcode": "..." } 结构
// 2. `CUSTOM_HEADERS`: 可选，JSON 字符串对象，用于覆盖默认 Headers
export default {
    /**
     * 处理所有 HTTP 请求 (fetch 事件)
     * 仅允许通过 Cron Trigger 触发的请求
     */
    async fetch(request, env, ctx) {
        // 1. 检查请求来源是否为定时触发器
        // 定时触发器请求不会设置 request.method 或 request.headers['cf-ew-next'] 
        // 且通常 Worker 的定时任务不会通过 fetch 事件处理 HTTP URL 访问。

        // 明确拒绝所有 HTTP URL 访问，只响应 Cron Triggers
        if (request.url.startsWith("http")) {
            return new Response("Unauthorized: This Worker is configured to respond only to scheduled (Cron) triggers.", { status: 403 });
        }

        // 理论上 Worker 的 HTTP 触发总会是 'fetch' 事件。
        // 如果 Worker URL 被直接访问，上面的 check 应该能捕获。
        // 为了安全起见，如果代码逻辑只处理 scheduled 事件，fetch 中最好不包含任何业务逻辑。

        // 由于 Workers 平台的特殊性，当您配置了 Cron Trigger 时，
        // 触发的是 'scheduled' 事件，而不是 'fetch' 事件。
        // 因此，您只需要实现 'scheduled' 事件处理器，并确保 'fetch' 处理器拒绝所有外部HTTP请求。

        return new Response("Unauthorized: This Worker is configured to respond only to scheduled (Cron) triggers.", { status: 403 });
    },
    async scheduled(request, env, ctx) {

        let tokens = [];
        let headers = {};

        // 1. 读取 tokens
        if (env.KUJIEQU_TOKENS) {
            tokens = env.KUJIEQU_TOKENS;
        } else {
            return new Response(`Error parsing KUJIEQU_TOKENS environment variable: ${e.message}`, { status: 500 });
        }

        // 2. 读取自定义 headers
        if (env.CUSTOM_HEADERS) {
            headers = env.CUSTOM_HEADERS;
        } else {
            return new Response(`Error parsing CUSTOM_HEADERS environment variable: ${e.message}`, { status: 500 });
        }

        // 3. 执行签到
        if (tokens.length === 0) {
            return new Response("Execution failed: KUJIEQU_TOKENS is empty or invalid.", { status: 400 });
        }

        try {
            const result = await StartSign(tokens, headers);
            return new Response(result, {
                headers: { 'Content-Type': 'text/plain;charset=utf-8' },
                status: 200
            });
        } catch (e) {
            return new Response(`StartSign execution failed: ${e.message}`, { status: 500 });
        }
    }
};