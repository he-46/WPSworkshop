# SSH服务安装与测试指南

## 概述
本文档指导您如何在Windows系统上安装、配置和测试OpenSSH服务器，以便网络服务监控工具能够检测SSH服务。

## 前提条件
- Windows 10版本1809或更高，或Windows 11
- 管理员权限
- 网络连接（用于下载OpenSSH组件）

## 安装步骤

### 方法1：使用安装脚本（推荐）

1. **以管理员身份打开PowerShell**
   - 按 `Win + X` 键
   - 选择 **Windows PowerShell（管理员）** 或 **终端（管理员）**
   - 如果看到用户账户控制提示，点击 **是**

2. **导航到监控工具目录**
   ```powershell
   cd d:\a-git\heyuhang\week05\homework\monitor
   ```

3. **运行安装脚本**
   ```powershell
   .\install-ssh.ps1
   ```

4. **按照脚本提示操作**
   - 脚本会自动检查管理员权限
   - 安装OpenSSH服务器组件
   - 启动SSH服务
   - 配置防火墙规则
   - 验证安装结果

### 方法2：手动安装

如果脚本无法运行，可以手动执行以下命令：

```powershell
# 1. 安装OpenSSH服务器组件
Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0

# 2. 启动SSH服务
Start-Service sshd

# 3. 设置开机自动启动
Set-Service -Name sshd -StartupType 'Automatic'

# 4. 配置防火墙规则
New-NetFirewallRule -Name sshd -DisplayName 'OpenSSH Server (sshd)' -Enabled True -Direction Inbound -Protocol TCP -Action Allow -LocalPort 22
```

## 验证安装

### 方法1：使用测试脚本
```powershell
cd d:\a-git\heyuhang\week05\homework\monitor
.\test-ssh-connection.ps1
```

### 方法2：手动验证
```powershell
# 检查服务状态
Get-Service sshd

# 测试端口连接
Test-NetConnection -ComputerName localhost -Port 22

# 使用SSH客户端测试
ssh localhost
```

### 方法3：使用监控工具测试
```powershell
cd d:\a-git\heyuhang\week05\homework\monitor

# 使用原始配置文件测试（包含SSH服务）
go run cmd/monitor/main.go --config configs/config.json --timeout 5 -v

# 或使用专门的SSH测试配置
go run cmd/monitor/main.go --config test-ssh-config.json --timeout 5
```

## 常见问题

### 1. 安装失败："请求的操作需要提升"
**原因**：没有以管理员身份运行PowerShell
**解决方案**：以管理员身份重新运行PowerShell

### 2. 服务启动失败
**可能原因**：
- OpenSSH组件未正确安装
- 端口22被其他程序占用
- 防火墙阻止

**解决方案**：
```powershell
# 重新安装组件
Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0

# 检查端口占用
netstat -ano | findstr ":22"

# 重启服务
Restart-Service sshd
```

### 3. 连接测试失败但服务正在运行
**可能原因**：防火墙阻止
**解决方案**：
```powershell
# 检查防火墙规则
Get-NetFirewallRule -Name sshd

# 启用或重新创建规则
Enable-NetFirewallRule -Name sshd
# 或
New-NetFirewallRule -Name sshd -DisplayName 'OpenSSH Server' -Enabled True -Direction Inbound -Protocol TCP -Action Allow -LocalPort 22
```

## 监控工具集成

### 配置文件说明
原始的 `configs/config.json` 包含SSH服务测试：
```json
{
  "name": "SSH服务",
  "address": "localhost:22",
  "protocol": "tcp"
}
```

### 预期结果
安装SSH服务后，监控工具应该显示：
```
[✓] SSH服务 (localhost:22) - XX.XXXXms (重试: 0次)
```

### 成功率计算
- 安装前：SSH服务失败，影响整体成功率
- 安装后：SSH服务成功，提高整体成功率

## 维护说明

### 启动/停止服务
```powershell
# 启动服务
Start-Service sshd

# 停止服务
Stop-Service sshd

# 重启服务
Restart-Service sshd

# 查看服务状态
Get-Service sshd
```

### 卸载SSH服务
```powershell
# 停止服务
Stop-Service sshd
Set-Service -Name sshd -StartupType 'Disabled'

# 卸载组件
Remove-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0

# 删除防火墙规则
Remove-NetFirewallRule -Name sshd
```

## 安全注意事项

1. **强密码**：确保Windows账户有强密码
2. **密钥认证**：建议使用SSH密钥而非密码
3. **防火墙**：只允许可信IP访问SSH端口
4. **日志监控**：定期检查SSH访问日志

## 联系支持

如果遇到问题：
1. 检查本文档的"常见问题"部分
2. 运行测试脚本获取详细错误信息
3. 查看Windows事件查看器中的系统日志

---
*文档最后更新：2026年4月16日*
