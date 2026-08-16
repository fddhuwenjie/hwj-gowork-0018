# HTTP 接口

服务使用 JSON 请求和响应，默认监听 `:8080`。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/joints` | 登记伸缩缝 |
| POST | `/inspections` | 提交巡检记录 |
| POST | `/diseases` | 创建病害 |
| POST | `/diseases/{diseaseID}/repair-orders` | 创建维修单 |
| POST | `/diseases/{diseaseID}/review` | 提交复验结果 |
| GET | `/bridges/{bridgeID}/diseases` | 查询未关闭病害 |
| GET | `/bridges/{bridgeID}/risk-summary` | 查询最高风险等级 |

风险等级使用 `低`、`中`、`高`；复验结果使用 `pass` 或 `fail`。业务冲突返回 `409`，参数错误返回 `400`，资源不存在返回 `404`。
