# 插图绘制记录

本组八张图使用内置 `image_gen` 工具，采用参考图引导的重绘模式，替换上一版插画。未使用 CLI/API 回退、Python 绘画或拼贴。项目使用的选定版本位于本目录。

参考来源：

- [用户指定的《魔法使之夜》CG 图集](https://www.ymgal.games/co/picset/218554194414534656)：重点参考有珠的脸型、深色眼睛、发型轮廓与原作氛围。
- [TYPE-MOON 官方角色](https://typemoon.com/products/mahoyo/character/) 与 [官方画廊](https://typemoon.com/products/mahoyo/gallery/)：校准服装、表情和绘制风格。

原作图片仅保存在本地忽略的参考目录，不提交或随包分发。所有输出均为 AI 同人插画，非官方 CG。软件记录册、任务纸签与小剧场是本项目的非原作番外设定；纸兔只是任务的视觉比喻，不宣称对应原作魔术机制。图中名称与状态不是实际 UI。

普通比例插画优先表现人物与洋馆氛围；四格采用可爱的 SD 比例。青子热情直率，有珠内敛安静。不使用电脑、机柜、手机或现代仪表盘。

## 通用提示词

输入 1 为上一版待替换的插画；输入 2–5 为官方人物图、用户指定图集的有珠近景、官方有珠读书 CG。参考只用于人物和风格，不复制构图。

```text
Use case: illustration-story. Redraw the rejected README illustration in input image 1 completely as a new composition; keep ONLY the two character identities, discard every face, pose, costume, prop and rendering choice from image 1. Inputs 2 onward are authoritative original-game character and CG references for identity and visual treatment, not scenes to copy.
Characters: Aoko Aozaki and Alice Kuonji from Mahoutsukai no Yoru. Alice MUST resemble the original references: narrow delicate face, small straight mouth, very dark near-black navy irises, straight dark navy-black hair falling in fine pointed strands nearly to shoulders, long uneven bangs, restrained reserved expression, no bright blue eyes or generic rounded bob. Indoor Alice wears a Victorian long black dress with puffed long sleeves and a single broad white high bib collar, not a two-piece Peter Pan collar; outdoor Alice wears the black fur hat and dark fur-edged cape. Aoko has very long chestnut brown hair, original bright turquoise blue irises, energetic confident but warm personality, red button-front jumper dress over a long-sleeved black turtleneck with opaque black tights.
Art direction: closest to the provided original Mahoyo 2D visual-novel CG references: delicate spare linework, restrained cel-painted facial shadows, atmospheric hand-painted backgrounds, deep muted color, tender believable faces. Make them charming and cute through expression and storytelling, no glossy generic AI anime faces, no photorealism, no plastic 3D or huge shiny gradients. Canon-consistent late-1980s Misaki and Kuonji mansion. Entirely original fan illustration, not an official CG. All figures fully clothed. No laptops, computers, phones, monitors, server racks, office dashboards, random modern devices, or invented extra people. Software may appear only as a whimsical clearly fictional magic ledger/paper metaphor, not actual software UI. No watermark, no signature, no official branding logo.
```

## 1. mansion

文件：[`mahoyo-mansion.png`](mahoyo-mansion.png)

最终提示词为通用提示词加以下场景描述：

```text
Wide 16:9 hero scene. Snowy blue dusk outside the mansion's tall windows; warm dim lamplight inside. Both girls clearly visible waist-up or more. Aoko cheerfully leans toward Alice with a little handwritten task scroll, Alice seated in an olive green velvet chair gives a tiny skeptical side glance while carefully holding a teacup. A heavy closed book on the side table titled exactly "Server Installer" and a few paper slips with small green wax-seal check marks subtly connect to the user's software. No dialogue or other text. Keep broad quiet visual breathing room, enchanting storybook-like composition, ordinary proportions and original-game face style. Alice looks quietly adorable, not stern adult office worker. Warm tea, winter, cozy friendship.
```

## 2. alice-tea

文件：[`mahoyo-alice-tea.png`](mahoyo-alice-tea.png)

最终提示词为通用提示词加以下场景描述：

```text
Wide 3:2 intimate solo portrait of Alice reading on the original mansion's olive-green Victorian sofa with a cup of tea on a side table. Afternoon amber light, lace shadows, simple subdued background. Capture her original delicate face in a three-quarter view, small neutral mouth with the barest softened expression, eyes dark and thoughtfully half-lowered. Long black dress with white high bib, book open on lap, one hand gently turning a page. A little bookmark says exactly "CHECK". A tiny paper rabbit rests on the book corner. Cute in a reserved subtle way. No Aoko, no captions, no dialogue, no software interface. Beauty and precise Alice likeness first.
```

## 3. comic-start

文件：[`mahoyo-comic-start.png`](mahoyo-comic-start.png)

最终提示词为通用提示词加以下场景描述：

```text
Create a charming horizontal FOUR-PANEL manga strip, left to right, clean borders and warm ivory gutters, subtle hand-painted pastel backgrounds in mansion sitting room. Cute super-deformed SD/chibi versions of original Aoko and Alice (roughly 3 heads tall) while preserving their distinctive bangs, hair lengths, dark Alice eyes and turquoise Aoko eyes. Simple restrained expressions for Alice; broad comic energy for Aoko. Software theme: beginning a deployment. Exact readable simplified-Chinese dialogue only as specified and book title.
Panel 1: Aoko proudly opens a magic task ledger titled "Server Installer", with two little paper house-shaped target tokens nearby. Aoko bubble: "这次一口气搞定！"
Panel 2: Aoko enthusiastically reaches toward the big green wax seal in the ledger. No speech, just motion.
Panel 3: Alice quietly catches her sleeve and points to a checklist, perfectly deadpan. Alice bubble: "目标地址，确认了吗？"
Panel 4: Aoko freezes with one comically tiny sweatdrop and checks the paper slips; Alice drinks tea. Aoko small bubble: "……再看一眼。"
No computers or actual hardware. Avoid generic kawaii mascot faces; Alice reserved cuteness, Aoko lively and slightly impatient. Text must be clean and legible, no extra invented text.
```

## 4. comic-check

文件：[`mahoyo-comic-check.png`](mahoyo-comic-check.png)

最终提示词为通用提示词加以下场景描述：

```text
Create a charming horizontal FOUR-PANEL manga strip, left to right, clean borders and warm ivory gutters, mansion tea-table setting. Cute super-deformed SD/chibi Aoko and Alice about 3 heads tall, consistent with original hair and costumes; Alice is the quiet sensible foil, dark eyes, subtle expression. A playful software checking story through magical PAPER only.
Panel 1: Aoko displays two almost-identical sealed parchment file parcels with confidence. Aoko bubble: "看起来一模一样！"
Panel 2: Alice takes a magnifying glass and compares two small strips bearing identical neat abstract fingerprint marks; small label on paper exactly "SHA256". No dialogue.
Panel 3: Alice places one green check seal on a ledger titled exactly "Server Installer". Alice bubble: "摘要也要一致。"
Panel 4: Aoko puts down her dramatically glowing magic wand and sits politely with a cup. Aoko bubble: "好，听你的。"
Cute understated comic timing, beautiful muted cel-painted warm palette, clean readable simplified-Chinese speech. No futuristic floating HUD, no computer or servers, no watermark.
```

## 5. aoko-snow

文件：[`mahoyo-aoko-snow.png`](mahoyo-aoko-snow.png)

最终提示词为通用提示词加以下场景描述：

```text
Wide 3:2 solo original illustration of Aoko on the wintry path climbing toward Kuonji mansion in Misaki at sunset, warm orange sky against dusty violet snow and bare branches. Normal character proportions, medium shot with beautiful original-game face, long chestnut hair moving in wind, vivid turquoise eyes and a cheerful confident small smile, red jumper dress over black turtleneck under an open pale winter coat. She hugs a paper folio with a small bookmark labeled exactly "Server Installer"; the folio is an ordinary period-appropriate book, not an electronic device. Her breath visible in cold air; tender and cute but not super-deformed. No Alice, no dialogue, no fantasy monsters, no city neon. Charm and quiet beauty first.
```

## 6. garden

文件：[`mahoyo-garden.png`](mahoyo-garden.png)

最终提示词为通用提示词加以下场景描述：

```text
Wide 16:9 night garden illustration outside the Kuonji mansion. Aoko in red jumper, black turtleneck, and pale winter coat leans playfully toward Alice; Alice in the reference black fur hat and dark fur-edged cape looks up with a tiny surprised expression. A small flock of ordinary folded-paper rabbits carrying little green sealed task notes hop through snowy bushes, a whimsical ORIGINAL metaphor for the software's many parallel tasks. No implication this is canonical plot. Moonlight silver and muted ultramarine, just a restrained turquoise glow on one note in Aoko's hand, mansion warm windows behind them. Keep both original-game faces small and tender, simple matte facial cel coloring, handsome painterly snowy setting, no glitter explosion. No text, dialogue, interfaces, computers, server machines, giant magic circles, or extra characters.
```

## 7. comic-retry

文件：[`mahoyo-comic-retry.png`](mahoyo-comic-retry.png)

最终提示词为通用提示词加以下场景描述：

```text
Horizontal FOUR-PANEL mini manga, left to right, warm ivory gutters, cute SD/chibi Mahoyo original Aoko and Alice around three heads tall, mansion study with paper rabbits representing parallel software tasks. No actual machines. Keep Alice dark-eyed, reserved small mouth and correct pointed bangs; Aoko long brown hair and blue eyes, expressive.
Panel 1: Three folded-paper rabbits carry scrolls from a book titled exactly "Server Installer". Aoko bubble: "一起出发！"
Panel 2: Two rabbits return with tiny green check seals; the third sits under a closed little wooden door with one red cross task tag. No dialogue.
Panel 3: Aoko rolls her sleeves up, ready to send ALL the rabbits out again. Alice gently places a hand on the two successful ones. Alice bubble: "只重试失败的。"
Panel 4: Only the third rabbit trots away again, Alice resumes her tea; Aoko quietly admires her. Aoko bubble: "有珠，真可靠。"
Restrained cute comedy, crisp simple cel painting, charming warm wood and muted winter blue, clean legible simplified-Chinese bubbles. No romantic fanservice, technology props, extra invented words, or excessive decorations.
```

## 8. comic-finish

文件：[`mahoyo-comic-finish.png`](mahoyo-comic-finish.png)

最终提示词为通用提示词加以下场景描述：

```text
Horizontal FOUR-PANEL mini manga left to right, warm ivory gutters, cute SD/chibi Aoko and Alice at mansion sitting-room tea table in moonlight. Consistent original identities and winter/indoor clothes; Alice has straight pointed dark hair, near-black eyes and broad white high bib collar on long black dress, NOT rounded Peter Pan collar. Aoko red jumper and black turtleneck. Cozy ending to a playful software-deployment story.
Panel 1: Aoko exhausted but triumphant leans back; open magic ledger titled exactly "Server Installer" holds several small green check seals. Aoko bubble: "总算都完成啦！"
Panel 2: Alice silently files the result sheets into a dark bound record book and places it neatly on the shelf. Book spine text exactly "执行记录". No dialogue.
Panel 3: Aoko reaches for a cookie on the tea tray while asking: "现在可以喝茶了吧？"
Panel 4: Alice quietly slides a teacup to her with a very tiny smile while Aoko beams. Alice bubble: "这次，可以。"
Soft moonlit blue and mellow lamplight, delightful understated character acting, no giant smiles for Alice, no tech devices, UI screens, server boxes, extra dialogue or watermark. Put beauty and humor before documentation.
```

