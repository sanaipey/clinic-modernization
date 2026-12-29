# Setup: running the coding agent safely

This note explains how I run Claude Code (my coding agent) on this project inside a
Docker container, and why I set it up the way I did. I first wrote it on 16 December 2026
for Module 1 of the LaunchCode Agentic Engineer course. It is my starting point. I expect
to change some of these choices as the course goes on.

If you want more detail, see the [agent container runbook](docs/runbooks/agent-container.md)
and the [design decision record](docs/architecture/decisions/0009-coding-agent-container.md).

## At a glance

| What | Answer |
|---|---|
| Build command | `docker compose --profile agent build agent` |
| Run command | `docker compose --profile agent run --rm agent`, then type `claude` |
| What the agent can see | Only this project folder, which shows up inside the container as `/workspace` |
| Network | Two private Docker networks: one that can reach the internet, and one that can only reach the database |
| Smoke test | I asked Claude to write a summary of the project to `/workspace/agent-summary.md` (section 5) |
| Smoke test output | Copied exactly as it appeared (section 5) |
| Security choices | Section 6 |

## 1. Building the container

Start Docker Desktop. Make sure you have a `.env` file (copy `.env.example` if you don't).
Then, from the project folder, run:

```bash
docker compose --profile agent build agent
```

This creates an image called `clinic-agent:0.2.0` from the [`Dockerfile`](Dockerfile) in
the project folder. It starts from the LaunchCode course image, which already has Claude
Code, and adds the tools this project needs: Go 1.27.5, Node 26.15.0 and a MySQL client.

No project files are copied into the image while it is built. That means my `.env` file,
which holds the database passwords, can never end up inside the image.

If you prefer plain Docker over Docker Compose, this does the same build:
`docker build --platform linux/amd64 -t clinic-agent:0.2.0 .`

## 2. Running the container

```bash
docker compose --profile agent run --rm agent
```

That opens a shell inside the container. Type `claude` to start the agent, and `exit` to
leave.

All the safety settings live in [`compose.yaml`](compose.yaml), so I don't have to remember
to type them every time:

| Setting | What I chose |
|---|---|
| Project folder | This folder only, shown inside as `/workspace` |
| `.env` file | Replaced with an empty, read-only file, so the agent can't read my passwords |
| Claude login | Saved in a separate Docker volume called `claude-auth`, so I only log in once |
| Caches | Saved in Docker volumes, so installs are faster the next time |
| Network | Two private Docker networks (not the Mac's own network). `agent_net` can reach the internet. `data_net` has no internet and only reaches MySQL |
| Database | Two limited accounts: one can only read data, and one can only use throwaway test databases. Never the root account |
| Extra limits | Most Linux admin powers are removed, the agent can't give itself more, and the number of processes is capped |
| Not shared at all | My home folder, Desktop, Downloads, SSH keys, cloud logins and Docker itself |

`--rm` deletes the container when I exit, so anything the agent left outside the project
folder disappears.

## 3. What stays and what goes

| Location inside the container | Does it survive after exit? | What it's for |
|---|---|---|
| `/workspace` | Yes. It is this project folder on my Mac | The code, and any files I asked the agent to write |
| `/claude-auth` | Yes | The Claude login only |
| `/workspace/frontend/node_modules`, `/root/.cache`, `/root/go` | Yes, but safe to delete | Downloaded packages and build caches |
| `/tmp` and everything else | No. It's gone when the container exits | Scratch files and temporary downloads |

## 4. Checking the boundaries (Step 4)

I ran a short check script inside the container
(`docker compose --profile agent run --rm -T agent bash -s`). This is the output from
16 December 2026:

```
== whoami / pwd
root
/workspace
== /workspace contains the project
Dockerfile Dockerfile.dockerignore README.md VERSION backend compose.yaml database demo docs evaluations frontend infrastructure scripts 
== mounts into this container (mount point, source type)
/ overlay
/claude-auth ext4
/etc/hostname ext4
/etc/hosts ext4
/etc/resolv.conf ext4
/root/.cache ext4
/root/go ext4
/workspace fakeowner
/workspace/.env fakeowner
/workspace/frontend/node_modules ext4
== sensitive host paths (all should be absent)
absent   /Users
absent   /Users/sheila
VISIBLE  /home
absent   /root/.ssh
absent   /root/.aws
absent   /root/.config/gcloud
absent   /root/.kube
absent   /root/.docker
absent   /root/Desktop
absent   /root/Downloads
absent   /var/run/docker.sock
== docker CLI
not installed
== host .env as seen inside
160
0
== env vars with PASSWORD/TOKEN/KEY in the name (names only)
GPG_KEY
== networks: can reach mysql (private) and the internet?
mysql resolves (data_net)
api.anthropic.com HTTP 404
```

What this tells me:
- My project is there, and my Mac's home folder, SSH keys, cloud logins and Docker are not.
- `/home` shows up, but it's an empty folder that comes with the image. Nothing from my Mac
  is in it.
- `GPG_KEY` sounds like a secret but isn't. It's a public key ID that comes from the base
  image.
- The `.env` the agent sees is the empty stand-in file (160 bytes, no passwords).
- The agent can reach the database and the internet. The 404 just means the Anthropic
  website has no page at that address; the connection worked.

Then I checked what survives. I wrote one file to `/tmp` and one to `/workspace`, exited,
and opened a fresh container:

```
--- container 1: write one file to /tmp and one to /workspace, then exit
-rw-r--r--/tmp/scratch-test.txt
-rw-r--r--/workspace/persist-test.txt
--- container 2 (fresh): which file survived?
gone     /tmp/scratch-test.txt
present  /workspace/persist-test.txt
--- host Mac: the /workspace file is in the project folder
persist-test.txt
```

The `/tmp` file was gone and the `/workspace` file was still there, on my Mac. I deleted
the test file afterwards.

## 5. Starting Claude and the smoke test (Steps 5 and 6)

**Starting Claude (Step 5).** I opened the container, typed `claude`, and logged in through
my browser. The course image saves the login to the `claude-auth` volume, so every
container after that starts already logged in.

**The smoke test (Step 6), 16 December 2026.** I asked Claude to look through the project
and write a short summary of it to `/workspace/agent-summary.md`. I only let it read files
and write that one file. It could not run commands or use the web.

This is the command I ran:

```bash
docker compose --profile agent run --name clinic-agent-smoke -T agent bash -s < smoke.sh
```

`smoke.sh` runs this inside the container:

```bash
claude -p "Smoke test. Summarize this repository's structure: each top-level folder and what it contains, the tech stack, and the exact command that runs the full test suite. Keep it under 40 lines of Markdown. Write it to /workspace/agent-summary.md. Do not create or modify any other file. When done, reply with one line confirming the file path and its line count." \
  --allowedTools "Read,Glob,Grep,Write" --disallowedTools "Bash,WebFetch,WebSearch" --permission-mode acceptEdits
```

Terminal output, copied exactly (it took 63 seconds and finished with exit code 0, which
means no errors):

```
$ claude --version
2.1.209 (Claude Code)
$ claude -p "<smoke-test prompt>" --allowedTools "Read,Glob,Grep,Write" --disallowedTools "Bash,WebFetch,WebSearch" --permission-mode acceptEdits
`/workspace/agent-summary.md` written — 38 lines.
```

Then I checked on my Mac:

```
$ git status --short
?? agent-summary.md
?? setup.md
$ wc -l < agent-summary.md
     144
```

The summary file was there on my Mac. The only other new file was this `setup.md`, which I
had started before the test. I also looked at everything the agent changed inside the
container (`docker diff`). Apart from the summary, it only wrote Claude's own session files
and some scratch files in `/tmp`, and those were all deleted with the container. **Nothing
on my Mac outside the project folder was touched.**

**Result: it passed, but I found three things worth noting.**
- **Claude got its own report wrong.** It said the file was 38 lines. It was actually 144,
  far over the 40-line limit I set. I can't just take the agent's word for what it did; I
  have to check.
- **It handed part of the job to a helper agent (a "subagent").** My settings didn't block
  that. Next time I'll block it too.
- **It found two real mistakes in my README** (an old file location, and a folder wrongly
  described as empty). I fixed both.

I kept Claude's summary exactly as it wrote it, along with the terminal output, in
[evaluations/smoke-test-2026-12-16/](evaluations/smoke-test-2026-12-16/agent-summary.md).

**Four more smoke tests (22 December 2026).** I also tried the other four example tasks
from the course. Each time I only gave Claude the tools that task needed, blocked web
access and helper agents, and then checked the result myself. Everything is saved in
[evaluations/smoke-tests-2026-12-22/](evaluations/smoke-tests-2026-12-22/README.md).

| What I asked Claude to do | Result | What I found when I checked |
|---|---|---|
| Run the project's tests and summarize the results | Passed | Its summary was correct |
| Write one small, low-risk test file | Passed | The new test (`logging_test.go`) passes on my Mac, so I kept it |
| Find gaps in the setup docs and draft a short `DEVELOPMENT.md` | Not used | Its main command could never work, and it made a claim it couldn't back up |
| Run the code formatters in check-only mode | Passed, nothing changed | It correctly found 16 frontend files that aren't formatted, and noticed that my test script doesn't check formatting |

One thing I learned: `claude -p` reads everything after it in a piped script, so any
commands placed after it never run. Put the `claude` line last.

## 6. Why I made these security choices (for now)

**Why the agent only sees this project folder.** It needs the code, the database scripts
and the Git history, and nothing else. If my home folder isn't shared, the agent simply
can't reach my SSH keys, cloud logins, other projects or personal files. That's much safer
than telling it not to look.

**Why my `.env` file is hidden.** It holds the MySQL root password. The agent only gets the
two limited database accounts it needs to run tests.

**Why the agent can't use Docker.** If it could, it could start a new container with my
whole Mac shared into it, which would undo every other protection.

**Why two networks.** The database sits on a network with no internet access. The agent
needs the internet to talk to Claude and to download packages, so it has a second network
for that. Right now it can reach any website. Limiting it to just the sites it needs
(Anthropic, npm and the Go package server) is on my to-do list.

**Why it runs as root.** The course image needs it to keep the Claude login working. I
removed most admin powers and stopped it from gaining new ones. Running as a regular user
is also on my to-do list.

**What survives and why.** Only the code, the Claude login and the caches. Everything else
is thrown away on exit, so leftover files can't pile up.

**What never goes into the container.** My GitHub and GitLab logins (I push from my Mac
after reviewing the changes myself), real patient data (this project only has made-up
data), and any real clinic system.

**When I'll change this.** Only when the agent actually needs another tool, file, password
or website for this project. When I do, I'll write down the change here.
