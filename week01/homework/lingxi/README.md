# 灵犀 AI 对话助手 - 开发过程与问题解决记录

**姓名**：何宇航

**学校**：武汉理工大学

**学号**：1023004609

**完成日期**：2026年3月22日

## 项目目标

实现一个纯前端的 AI 对话助手，仿 WPS 灵犀风格，使用阿里云百炼（通义千问系列）API，支持以下核心功能：

- 欢迎页 + 快捷建议卡片
- 流式输出 + 打字机效果
- Markdown 渲染、代码高亮、复制代码块
- 深色/浅色主题切换（localStorage 持久化）
- 图片上传 + 多模态对话
- 连续多轮对话（上下文保持）
- 清空对话后回到欢迎页

## 开发中遇到的主要问题

### 问题 1：模型没有连续对话能力（每次回答都像失忆）

**现象**  
第一次提问正常，第二句追问“刚才说了什么”时，模型完全不记得上文，回答像全新对话。

**原因**  
API 调用时每次只发送了当前用户输入，没有把历史对话一起传给模型。大模型本身是无状态的，上下文完全依赖请求中的 messages 数组。

**解决方式**  
- 维护全局 messagesHistory 数组，初始包含 system prompt
- 每次用户输入 → push {role: "user", content: ...}
- 调用 API 时把完整 messagesHistory 作为参数发送
- 流式回复结束后，把 assistant 的完整内容 push 进数组
- 清空对话时重置数组，只保留 system prompt

**效果**  
连续追问、引用上文、图片描述后追问细节都能正常衔接。

### 问题 2：从欢迎页输入框直接发送后，没有切换到对话界面

**现象**  
欢迎页输入内容按回车，用户消息显示出来了，但欢迎页不隐藏，对话区不出现，看起来像没跳转。

**原因**  
sendMessage 函数里缺少或条件判断错误，导致 showChat() 没有被调用。  
尤其是清空对话后，hasShownChat 仍为 true，下次输入时跳过了切换逻辑。

**解决方式**  
- 在 sendMessage 最开头强制调用 showChat() 或 classList 操作
- 更可靠的做法：在清空对话时显式重置 hasShownChat = false
- 同时清空 input.value 并 disabled 发送按钮，确保状态同步

```js
clearBtn.onclick = () => {
    messages.innerHTML = "";
    messagesHistory = [/* system prompt */];
    welcome.classList.remove("hidden");
    chat.classList.add("hidden");
    hasShownChat = false;          // ← 关键修复
    input.value = "";
    sendBtn.disabled = true;
    input.focus();
};
```

**效果**  
清空后重新输入，能正常隐藏欢迎页、显示对话区、AI 正常回复。
### 问题 3：清空对话后输入框无法正常发送（或按钮不响应）
**现象**  
清空回到欢迎页后，输入内容按回车没反应，发送按钮一直灰色。  
**原因**  
清空时 input.value 被清空，但 oninput 事件未被触发，导致 sendBtn.disabled 状态没有同步更新。  
**解决方式**  
清空时手动调用一次 input.oninput()，强制刷新按钮状态或者在 oninput 里始终用 input.value.trim() 判断，不依赖其他变量。

```js
input.oninput = () => {
    sendBtn.disabled = !input.value.trim();
    // 高度自适应...
};

clearBtn.onclick = () => {
    // ... 其他代码
    input.value = "";
    if (input.oninput) input.oninput();  // 手动触发状态同步
};
```
## 最终实现要点总结

- 对话历史：messagesHistory 数组 + localStorage 可选持久化
- 界面切换：hasShownChat 标志位 + 清空时重置
- 输入区状态：oninput 实时判断 + 清空时手动同步
- 错误处理：catch 块显示错误到 aiDiv，console.error 记录
- 多模态：图片转 base64，content 用数组格式发送给视觉模型

**心得**

大模型 API 的上下文完全由调用方负责，前端必须主动维护历史。界面状态（显示/隐藏、按钮 enabled）必须和数据状态同步，手动触发事件或强制重置是常见手段。清空、重置、刷新三种场景都要单独考虑，避免状态残留。通过这些问题的逐个解决，项目从“能问能答”变成了“像正常聊天一样自然”的体验。此外，光靠前端大模型上下文能力有限，且安全性堪忧。如果想加下面这些功能，几乎必须引入后端：
用户登录 / 注册
对话标题 / 列表 / 搜索
收藏 / 分享单条对话
知识库 / 自定义 prompt
计费 / 剩余额度显示
敏感词过滤 / 内容审核
纯前端基本只能停留在“输入框 + 回复”的单页玩具级别。。

**后续可优化方向：**

- 历史过长时自动截断或总结
- 添加“正在生成...”动画
- 更好的移动端适配
- 美术方面优化
