<a href="https://timelinize.com">
	<picture>
		<source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/timelinize/timelinize/main/frontend/resources/images/logo-dark.svg">
		<source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/timelinize/timelinize/main/frontend/resources/images/logo-light.svg">
		<img src="https://raw.githubusercontent.com/timelinize/timelinize/main/frontend/resources/images/timelinize-light.svg" alt="Timelinize" width="400">
	</picture>
</a>
<hr>

[![godoc](https://pkg.go.dev/badge/github.com/timelinize/timelinize)](https://pkg.go.dev/github.com/timelinize/timelinize)
&nbsp;
[![Discord](https://dcbadge.limes.pink/api/server/C9dCnTW6qV?style=flat-square)](https://discord.gg/C9dCnTW6qV)

将照片和视频、聊天和消息、位置记录、社交媒体内容、联系人等资料整理到自己电脑上的一条时间线中，长期保存并掌握自己的数据。

Timelinize 几乎可以从任何地方导入数据，包括电脑、手机、在线账户、支持 GPS 的设备、各类应用、联系人列表和相机。

[用 Docker 安装汉化版](#用-docker-安装汉化版)

欢迎[加入 Discord](https://discord.gg/C9dCnTW6qV) 交流。

> [!TIP]
> 截图和视频中的时间线使用真实数据，并开启了**演示模式**。演示模式会模糊图片、随机替换姓名和其他标识，并隐藏部分真实位置。你的时间线会显示实际数据。

## 视频

**90 秒介绍**

[![Timelinize 简介](https://img.youtube.com/vi/B7h_oYAZQbo/0.jpg)](https://www.youtube.com/watch?v=B7h_oYAZQbo)

**30 分钟功能导览**

[![Timelinize 功能导览](https://img.youtube.com/vi/VRhtEjz6hws/0.jpg)](https://www.youtube.com/watch?v=VRhtEjz6hws)

## 截图

> [!NOTE]
> 界面仍在开发中。以下截图来自较早的版本，可用于了解各项功能。

|  |  |
| ---- | ---- |
| ![开发中的概览](https://github.com/user-attachments/assets/293cbe57-ac75-4c4b-b78a-b75f6d442d99) 概览中的气泡图显示，多年来哪些数据来源在一天的各个时段最活跃。 | ![时间线](https://github.com/user-attachments/assets/01f808c4-7b0e-4ad0-b12a-6398f6321272) 时间线按类型和时段对资料分组，便于回顾某一天或自定义的时间范围。 |
| ![条目详情](https://github.com/user-attachments/assets/41f5671c-df85-4af5-9f67-6358e7489442) 查看文本、照片、实况照片、视频、位置等各类条目的详细信息。 | ![文件选择器](https://github.com/user-attachments/assets/ecf2482e-58a5-434f-a0d2-f9b1274af106) 受浏览器 API 限制，应用使用自带的文件选择器。大部分数据可以通过它导入。此流程仍在完善。 |
| ![三维地图](https://github.com/user-attachments/assets/051031c1-0659-4388-b01f-475bb4d24490) 在三维地图上回顾事件发生的地点。轨迹颜色表示时间。 | ![地图上没有直接坐标的条目](https://github.com/user-attachments/assets/7ddbe3cd-4bdc-4d3a-be92-d9c41e29ee1b) Timelinize 可以通过实体关联多个来源，把没有直接坐标的条目显示在地图上，以灰色点或图钉标记。图中展示的是在教堂收到的一条短信。 |
| ![实体](https://github.com/user-attachments/assets/832c6bce-029c-4abf-943e-84253458a9f7) 人物、宠物、组织等实体均可筛选和整理。 | ![合并实体](https://github.com/user-attachments/assets/932259b1-fc1d-40bc-b27d-a58e37537c4c) 信息足够时，应用会识别不同来源中的同一实体。也可以手动合并。 |
| ![对话](https://github.com/user-attachments/assets/0973df3c-eba9-49b8-b369-0e44f4120c37) 应用根据条目与实体之间的关系，汇总不同来源的对话。 | ![对话详情](https://github.com/user-attachments/assets/62ece383-6702-47ed-8f11-6c95af0cc3de) 在同一个对话中查看与某人往来的 Facebook 消息和短信，也可以查看表情回应。 |
| ![相册](https://github.com/user-attachments/assets/fe89db8e-66b1-4854-9d47-a774bf20961f) 浏览和筛选来自照片图库、聊天消息、社交媒体等来源的图片和视频。 | |

## 使用流程

1. **获取数据。** 从应用、在线账户或设备导出自己的数据，例如从 Google Takeout 申请归档。Apple iCloud、Facebook、Twitter/X、Strava 和 Instagram 等服务也提供类似的导出功能，以满足 GDPR 的要求。部分服务需要几天才能生成归档，建议提前申请。[数据准备指南](https://timelinize.com/docs/data-preparation)
2. **用 Timelinize 导入数据。** 保留原始格式和目录结构即可。应用可尝试识别无需预先解压的 `.tar` 和 `.zip` 归档。导入的数据由 SQLite 数据库索引，文件按日期存放在磁盘上，可以直接浏览。
3. **浏览和整理。** 使用不同视图和筛选条件回顾过去的时刻，整理个人或家庭历史。
4. **按需重复以上步骤。** Timelinize 会跳过相同的已有数据，仅导入新内容。可以每隔几周或几个月更新重要账户的数据。

> [!CAUTION]
> Timelinize 仍在积极开发，稳定性有限。数据库结构还在变化，升级后可能需要重新创建时间线。请保留原始数据。

## 下载和运行

### 用 Docker 安装汉化版

汉化版 Docker 镜像已公开，无需登录 GitHub 或 GHCR 即可拉取。镜像支持 `linux/amd64` 和 `linux/arm64`。Windows 上的 Docker Desktop 请使用 Linux 容器模式。[公开镜像包](https://github.com/orgs/CodexSpaceSafe-Projects/packages/container/package/timelinize-zh)

安装并启动 Docker，然后在终端运行以下命令。

```shell
docker pull ghcr.io/codexspacesafe-projects/timelinize-zh:latest
docker run -d --name timelinize-zh -p 127.0.0.1:12002:12002 -v timelinize-zh-config:/app/.config/timelinize -v timelinize-zh-data:/repo ghcr.io/codexspacesafe-projects/timelinize-zh:latest
```

在浏览器打开 <http://127.0.0.1:12002>，在 **创建或打开时间线** 中输入 `/repo/我的时间线`。`timelinize-zh-config` 数据卷保存应用设置，`timelinize-zh-data` 数据卷保存 `/repo` 中的时间线数据。

要导入电脑上的文件，在 `docker run` 命令的镜像名称前加上 `--mount "type=bind,source=本机文件夹的绝对路径,target=/import,readonly"`，将 `source` 换成实际路径，再在导入页面选择 `/import`。如果容器已启动，需要用新参数重新创建它。

### 更新 Docker 镜像

先拉取新版镜像，再停止并移除旧容器。

```shell
docker pull ghcr.io/codexspacesafe-projects/timelinize-zh:latest
docker stop timelinize-zh
docker rm timelinize-zh
```

重新运行上面的 `docker run` 命令，沿用原有数据卷和导入目录挂载。新容器会继续使用原数据卷中的设置和时间线。

向 `main` 推送会自动触发构建，成功后更新 `latest`。为汉化版提交创建并推送 `zh-v*` 标签时，会发布同名版本镜像，比如 `zh-v1.0.0`。[构建记录](https://github.com/CodexSpaceSafe-Projects/timelinize/actions/workflows/docker-publish.yaml?query=branch%3Amain)

### 原生安装

上游提供适用于各平台的[预编译版本](https://github.com/timelinize/timelinize/releases/latest)。汉化版也可以从本仓库的 `main` 分支源码构建。[安装指南](https://timelinize.com/docs/install)

## 开发

源代码编译步骤见[项目 Wiki 的开发指南](https://github.com/timelinize/timelinize/wiki/Develop)。

## 命令行界面

Timelinize 的 HTTP API 和命令行界面使用相同的命令。代码新增 HTTP API 端点时，命令行也会自动提供相应命令。

执行 `timelinize help` 查看命令列表。从源码运行时，可以执行 `go run main.go help`。JSON 或表单字段对应命令行参数和选项。

<!-- <details>

<summary>Wails 界面信息（已停用）</summary>

## Wails v2 原生界面

最后一个使用 Wails（v2）的提交是 b9b80838b2b92501139f2f0c5fab63921a7e6502，可供未来切回时参考。
最后一个可以运行并发布为开发预览版的 Wails 提交是 bcb0f732e01e5b0e34a142a35b658a1f328c4c6d。

2023 年 7 至 8 月，为提高稳定性和灵活性，项目从 Wails 切换到了客户端与服务器架构。
Wails 本身表现不错，主要问题在于 Webkit2GTK 性能不佳，在 Mac 上也频繁崩溃。

以下说明留作参考，对应提交的 README 中也有这些内容。

### 开发

在项目根目录运行以下命令。

#### Linux, macOS

```bash
$ wails dev
```

#### Windows

```powershell
$env:CC="zig cc"; $env:CXX="zig c++"; wails dev
```

交叉编译时运行以下命令。

```powershell
> $env:CC="zig cc -target x86_64-windows"; $env:CXX="zig c++ -target x86_64-windows"; wails dev
```

</details> -->

## 配置开发环境

可使用 GitHub Codespaces，或通过 Visual Studio Code 的 Dev Containers 扩展使用项目自带的开发容器。

### 在 VS Code 中开始开发

1. 安装 [Docker](https://www.docker.com/) 和 [VS Code 的 Dev Containers 扩展](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)。
2. 在 VS Code 中打开此项目。
3. 从活动栏打开**远程资源管理器**。
4. 点击**新建开发容器（+）**。
5. 选择**在容器中打开当前文件夹**。

这会启动一个包含构建所需依赖的 Docker 容器。

## 项目动机与愿景

长期规划见[标有 `long-term 🔭` 的议题](https://github.com/timelinize/timelinize/issues?q=is%3Aissue%20label%3A%22long-term%20%F0%9F%94%AD%22)。

我开始做这个项目有两个原因，也因此愿意投入许多晚间和周末的时间。

1. 我和亲人都很看重与家人的联系，无论他们还在世，还是已经离开。我想了解前辈们在意什么，在哪里生活、旅行和度过时光，学到了什么，又经历了怎样的艰难。世界和家乡发生的大事，乃至天气，怎样影响了他们？他们希望后人记住什么？许多问题只有他们亲自记录下来才有答案。如今，我们自己的生活已经留下很多资料。现在就可以从不同来源收集它们，为家人整理一条详实的生活时间线，也可以留给自己日后回顾。
2. 我们的生活留下了比以往更多的数字记录，但记录本身也更加容易消失。依赖集中式私有应用和云服务，意味着我们可能在服务关停时失去数据。我的资料归我所有，却可能只存放在公司手里。我创建 Timelinize，是为了把保存和管理数据的主动权拿回来。

想象一下，即使离线，你仍能在同一个界面查看所有在线账户和服务的数据。选中某一天，就能看到照片、视频、社交媒体帖子、去过的地方和走过的路线、邮件、文档、运动记录、身心状态，或当天听过的音乐。拉长时间范围，可以看到生活的全貌。机器学习可以根据内容归纳某一天、某个月或某一年的主要事件，甚至推荐值得冲印留念的内容。这就像一份自动整理的详细日记，完全由你掌控，也可以像写日记一样补充自己的想法。

还可以把个人时间线与公开的历史时间线对照，看看去过的地方如何变化，当时有什么新闻事件影响了你，以及当时的社会环境或天气如何。比如，回顾某年夏天时，你可能会发现家人之所以一直待在屋里，是因为连续两个月都热到了 43°C（110°F）。

除了按时间回顾，也可以按照片、帖子、位置、情绪等内容类别浏览，或用图表查看运动记录。

地图还能展示条目之间的空间关联。比如，一个人收到短信时恰好拍了带坐标的照片，或有 GPS 设备记录了位置，地图就可以用同一时段的位置记录展示这条短信。这样，你就能想起自己是在哪里收到外甥出生的消息的。

所有处理都在自己的电脑上运行，数据由你自己持有和管理。

如果每个人都有自己的时间线，理论上可以在不把所有资料交给同一家云服务的情况下，将它们汇总成记录人类历史的时间线。

## 项目历史

我大约在 2013 年开始做这个项目，当时甚至还没有构思 [Caddy](https://caddyserver.com)。最初我想自动备份 Picasa 相册，把照片保存在自己的硬盘上。那个项目叫 Photobak。Picasa 后来演变为 Google 相册，我也想备份发表在 Facebook、Instagram 和 Twitter 上的照片，并用 Google 位置记录补充照片中的地点信息。后来我意识到，家人也可以使用这套工具，于是把数据模型扩展为支持多个人物和实体。这样，家人之间可以分享时间线的部分内容，也可能在亲人离世后合并数据库，妥善保留他们的资料。如今，Timelinize 已经发展成一套用数字内容或数字化资料建立详细人生档案的工具，让记录可以统一整理、长期保存。

## 许可证

项目采用 AGPL。选择它是因为我不希望他人，尤其是企业，利用本项目的软件包开发专有或商业软件。项目的目标是让人们取回并管理自己的个人数据，我希望它不会延续或加剧封闭生态的问题。即使项目未来出现专有代码，我也希望它继续遵循这些理念和最初的目标。详见 [AGPL 许可证](LICENSE)。
