# AL-XJH 定制版维护与安装

## 分支约定

- `main` 原样同步 [komari-monitor/komari](https://github.com/komari-monitor/komari) 的 `main`，不保存定制提交。
- `custom` 保存定制和上游合并，替代原 `upgrade/komari-suite`。
- 仓库默认分支保持 `main`。安装定制版使用 [Releases](https://github.com/AL-XJH/komari/releases)，源码开发切换到 `custom`。

## 本次发行版

[1.7.1](https://github.com/AL-XJH/komari/releases/tag/1.7.1)

本体的 Linux amd64 和 arm64 二进制位于 Release 资产中。新安装可下载同一 Release 的 `install-komari.sh` 后运行，默认标准版渠道使用 AL-XJH/komari。升级已有实例前按 Release 中的 `UPGRADE.md` 备份程序和配套数据库。

默认后台前端以 komari-web 提交 `aba69cf6e98fe7aaab4f3f532d7a757db71502ec` 构建。`scripts/customize-frontend.mjs` 将 Linux Agent 安装命令指向 AL-XJH 的最新正式 Release，CI 和本地构建均应用此调整。Windows、macOS 和 Docker 入口沿用上游渠道，本轮没有为这些平台发布定制资产。

下载后在资产所在目录运行 `sha256sum --check SHA256SUMS`。按需下载时可仅校验实际使用的文件，保留 LICENSE 等许可材料。

Linux 二进制已完成生产构建，amd64 通过隔离 Linux 升级与上报验证。arm64 已交叉编译并检查 ELF，尚无 arm64 运行验证。没有访问或修改生产服务器。

## 后续同步

在已配置 upstream 远端的仓库内运行以下命令。主线推送使用正常的快进检查，发生历史改写时先复核差异。

```bash
git fetch upstream main
git push origin refs/remotes/upstream/main:refs/heads/main
git switch custom
git merge upstream/main
```

确认测试和构建通过后再推送 `custom`。本次没有设置定时同步任务。

