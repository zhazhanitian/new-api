# 13. miora-3d-t1 图生默认

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 10:34:58  |  模型：`miora-3d-t1`  |  档位：固定预估 35 积分

### 调用参数
```json
{
  "model": "miora-3d-t1",
  "metadata": {
    "images": [
      {
        "url": "https://seekingliren.oss-cn-hangzhou.aliyuncs.com/admin/uploads/1785809772583-jq2pzivz.jpeg"
      }
    ]
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 未传 | 本用例计价相关参数 |
| images | 1 张 | 本用例计价相关参数 |
| geometry_only | 未传 | 本用例计价相关参数 |
| 预估积分 | 35 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **287,700** |
| 预期预扣 USD | $0.5754 |
| 预期预扣 RMB | ¥4.200420 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 9.06s |
| task_id | `task_Dbz7aUwHFohYmijzjqSAtdS17Q8H5oml` |
| request_id | 202612300234586311870008268d9d6m4CpWdmT |

```json
{
  "model": "miora-3d-t1",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_Dbz7aUwHFohYmijzjqSAtdS17Q8H5oml"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 287,700 | 4.200420 |
| 消费日志 Quota | 287,700 | 4.200420 |
| **预扣金额** | **287,700** | **¥4.200420** |
| 预期扣减 | 287,700 | ¥4.200420 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 22 |
| 完成耗时 | 168.7s |
| progress | 100% |
| 输出文件数 | 4 |
| 查询 credits | 15 |
| 上游实际积分 | 15 |

**模型文件**: glb: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.glb  
obj: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.zip  
mtl: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.mtl  
texture_image: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266_texture.png

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 287,700 | ¥4.200420 |
| 平台记录最终消费 | 123,300 | **¥1.800180** |
| 按实际用量应付 | 123,300 | ¥1.800180 |
| 差额 | — | -¥2.400240（退还） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "created_at": 1798598280,
  "data": [
    {
      "preview_image_url": "",
      "type": "glb",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.glb"
    },
    {
      "preview_image_url": "",
      "type": "obj",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.zip"
    },
    {
      "preview_image_url": "",
      "type": "mtl",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.mtl"
    },
    {
      "preview_image_url": "",
      "type": "texture_image",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266_texture.png"
    }
  ],
  "object": "3d_job",
  "request_id": "a1d9f7fb-c348-4804-92de-3b2f83f94ca5",
  "result_credit_consumed": 15,
  "result_credit_details": "{\"generate_type_normal\":15}",
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_Dbz7aUwHFohYmijzjqSAtdS17Q8H5oml",
  "object": "3d.generation",
  "model": "miora-3d-t1",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.glb",
      "format": "glb"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.zip",
      "format": "obj"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266.mtl",
      "format": "mtl"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/e8943b81-b0f3-4d01-af48-265a7a509ce0_1798598266_texture.png",
      "format": "texture_image"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 15
  },
  "amount": "1.800180",
  "created_at": 1798598280,
  "submit_time": 1798598107,
  "finish_time": 1798598279
}
```

### 消费日志
```json
[
  {
    "id": 4266,
    "user_id": 1,
    "created_at": 1798598107,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 35.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "miora-3d-t1",
    "quota": 287700,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300234586311870008268d9d6m4CpWdmT",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.01644,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4267,
    "user_id": 1,
    "created_at": 1798598279,
    "type": 6,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "miora-3d-t1",
    "quota": 164400,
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
    "other": "{\"actual_quota\":123300,\"credits\":35,\"group_ratio\":1,\"model_price\":0.01644,\"pre_consumed_quota\":287700,\"task_id\":\"task_Dbz7aUwHFohYmijzjqSAtdS17Q8H5oml\"}"
  }
]
```
