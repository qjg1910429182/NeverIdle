# NeverIdle 加固版 0.2.4-hardened.1

基于 https://github.com/qjg1910429182/NeverIdle.git 的提交 `044be24305ee15d291153aa9af1f40f3ca6d4fbc`，保留 GPL-3.0 原许可证。本包包含源码、源码差异和预编译二进制；未推送 GitHub，也未在东京、春川部署。

## 范围

用于用户自愿运行的资源负载。不能保证避免 Oracle 回收、账户终止或收费；使用前核对自己的服务条款与实际必要性。PAYG 也不能由本软件保证永久保留。

默认固定占用3 GiB，CPU以整机15%为目标动态调整；业务利用率上升时控制器逐步降低负载，并非瞬时业务感知。CPUWeight=1和Nice=19是在争抢CPU时让步，不会主动释放3 GiB内存。OOMScoreAdjust=500提高被OOM选择的倾向，不能保证一定比所有业务先结束。

## 修改

- CPU工作线程各用独立4 MiB缓冲；调节字段改用原子读写，移除PID控制器全局指针依赖。
- 内存分配改为在启动CPU工作线程前完成，固定3 GiB保留到退出，不实现动态释放。
- 网络测速实现及其依赖已移除；传入非零-n或-c直接以错误码2退出。
- 拒绝无效CPU比例、NaN、无穷值和大于3 GiB的内存参数。
- 原生systemd：开机自启，失败10秒后重启；5分钟内最多5次启动，避免持续OOM重启风暴。
- 独立neveridle非登录用户，系统目录只读、用户目录不可见、独立临时目录、禁止提权、能力集清空。
- PrivateNetwork=yes、RestrictAddressFamilies=AF_UNIX、IPAddressDeny=any阻止服务访问网络。安装包本身不下载软件，运行无测速流量；现有其他服务的网络不受这个服务私有命名空间影响。
- CPUQuota=40%限制为全机合计0.4个CPU时间，适用于2-vCPU主机；MemoryMax=4G、MemorySwapMax=0、TasksMax=32。
- 不修改SSH、iptables/nft、sysctl、Xray、路由或现有业务。

## 编译

截图中的Go 1.27.1不是功能要求；上游go.mod要求更高工具链，本版实际用经过官方SHA256核验的Go 1.27.5源码编译。

```bash
go test ./...
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o dist/neveridle-linux-arm64 .
```

## 自行安装（东京和春川分别操作）

先核对实例身份和费用。将完整压缩包上传目标机，解压后进入目录：

```bash
bash install.sh --check
sudo bash install.sh --install
```

输入INSTALL才创建用户、安装文件、启用并启动服务。要求ARM64、2个在线CPU、至少8 GiB总RAM和5 GiB可用RAM、systemd及cgroup v2；已有服务/目录/用户会拒绝覆盖。安装失败清理本次新增服务与文件。

首次启动会占用3 GiB，不要与其他压力测试一起运行。状态检查：

```bash
systemctl status neveridle --no-pager
journalctl -u neveridle -n 30 --no-pager
systemctl show neveridle -p User -p MemoryCurrent -p CPUWeight -p PrivateNetwork
```

业务需要内存时直接停止即可释放分配：

```bash
sudo systemctl stop neveridle
```

手工stop不会被Restart=on-failure重新拉起。需要防止开机再启动，使用 `sudo systemctl disable --now neveridle`。

卸载：

```bash
sudo bash uninstall.sh
```

输入REMOVE确认，只删除该加固版服务、二进制及专用用户。安装包源码仍保留。

## 验证记录及限制

- go test ./...：参数检查、控制上下界、原子字段并发读写测试通过。
- go vet ./...：通过。
- 两个目标架构构建成功；ARM64未在ARM主机执行。
- AMD64本地实际运行3 GiB固定分配及1%CPU目标约9秒，RSS约3 GiB，SIGTERM正常退出；不是长期负载或CPU控制精度测试。
- 非零网络测速、周期CPU、NaN CPU和4 GiB参数都返回错误码2。
- shell语法检查及安装包SHA256检查通过。
- systemd单元通过语法检查；验证时仅将ExecStart临时替换为本地已构建文件，安装单元仍使用/opt/neveridle/neveridle。
- 未执行go test -race：当前环境没有C编译器。普通单元测试不能替代race检测。
- 尚未在干净Ubuntu ARM64目标机验证完整安装/卸载、权限隔离、断网和故障自动恢复。用户要求暂不操作目标机；本机没有sudo权限，因此没有绕过此限制。
