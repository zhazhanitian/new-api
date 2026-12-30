# 25. tripo-3d-p2 图生白模

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:57:39  |  模型：`tripo-3d-p2`  |  档位：图生 Geometry，预估 100 积分

### 调用参数
```json
{
  "model": "tripo-3d-p2",
  "metadata": {
    "images": [
      {
        "url": "https://seekingliren.oss-cn-hangzhou.aliyuncs.com/admin/uploads/1785809772583-jq2pzivz.jpeg"
      }
    ],
    "geometry_only": true
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 未传 | 本用例计价相关参数 |
| images | 1 张 | 本用例计价相关参数 |
| geometry_only | true | 本用例计价相关参数 |
| 预估积分 | 100 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **479,400** |
| 预期预扣 USD | $0.9588 |
| 预期预扣 RMB | ¥6.999240 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 1.05s |
| task_id | `task_5zn7Z9qT0dGJTYGdSwrqAfotroMGJkyG` |
| request_id | 202612300357394119950008268d9d6f7Dbd6Mm |

```json
{
  "model": "tripo-3d-p2",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_5zn7Z9qT0dGJTYGdSwrqAfotroMGJkyG"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 479,400 | 6.999240 |
| 消费日志 Quota | 479,400 | 6.999240 |
| **预扣金额** | **479,400** | **¥6.999240** |
| 预期扣减 | 479,400 | ¥6.999240 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 5 |
| 完成耗时 | 32.0s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 100 |
| 上游实际积分 | 100 |

**模型文件**: glb: https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7e0a4b3e-9bd2-4a5e-9ff3-7f7ad9892ed6.glb

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 479,400 | ¥6.999240 |
| 平台记录最终消费 | 479,450 | **¥6.999970** |
| 按实际用量应付 | 479,450 | ¥6.999970 |
| 差额 | — | +¥0.000730（补扣） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "completed_at": 1798603086,
  "created_at": 1798603086,
  "credits_consumed": 100,
  "id": "e3d017b6-91bd-49f8-8c74-b875707f685f",
  "input": {
    "model_version": "P2-20260801",
    "resource_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/tripo/input/1403774628/7e0a4b3e-9bd2-4a5e-9ff3-7f7ad9892ed6_input_1798603060153863632.jpeg"
  },
  "output": {
    "model_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7e0a4b3e-9bd2-4a5e-9ff3-7f7ad9892ed6.glb",
    "rendered_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7e0a4b3e-9bd2-4a5e-9ff3-7f7ad9892ed6_rendered.webp",
    "type": "image_to_model"
  },
  "result_credit_consumed": 0,
  "status": "success"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_5zn7Z9qT0dGJTYGdSwrqAfotroMGJkyG",
  "object": "3d.generation",
  "model": "tripo-3d-p2",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7e0a4b3e-9bd2-4a5e-9ff3-7f7ad9892ed6.glb",
      "format": "glb",
      "preview_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7e0a4b3e-9bd2-4a5e-9ff3-7f7ad9892ed6_rendered.webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 100
  },
  "amount": "6.999970",
  "created_at": 1798603086,
  "submit_time": 1798603060,
  "finish_time": 1798603086
}
```

### 消费日志
```json
[
  {
    "id": 4304,
    "user_id": 1,
    "created_at": 1798603060,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 100.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-p2",
    "quota": 479400,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300357394119950008268d9d6f7Dbd6Mm",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.009589,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4305,
    "user_id": 1,
    "created_at": 1798603086,
    "type": 2,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-p2",
    "quota": 50,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "",
    "other": "{\"actual_quota\":479450,\"credits\":100,\"group_ratio\":1,\"model_price\":0.009589,\"pre_consumed_quota\":479400,\"task_id\":\"task_5zn7Z9qT0dGJTYGdSwrqAfotroMGJkyG\"}"
  }
]
```
