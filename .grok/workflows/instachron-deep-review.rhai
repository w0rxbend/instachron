let meta = #{
    name: "instachron-deep-review",
    description: "Read-only skill swarm on instachron structure. Writes a review and a split plan. Does not edit Go or Vue.",
    when_to_use: "Deeper structural review after IMPROVEMENTS_PLAN.md. Smells, boundaries, gradual DDD splits.",
    phases: [
        #{ title: "Review", detail: "one reviewer per skill cluster" },
        #{ title: "Verify", detail: "skeptics check high-severity split claims" },
        #{ title: "Plan", detail: "write the review and the task plan" },
    ],
};

let review_schema = #{
    "type": "object",
    "required": ["narrative", "findings"],
    "properties": #{
        "narrative": #{ "type": "string" },
        "findings": #{
            "type": "array",
            "maxItems": 6,
            "items": #{
                "type": "object",
                "required": ["id", "severity", "file", "lines", "smell", "evidence", "treatment", "behavior_to_preserve"],
                "properties": #{
                    "id": #{ "type": "string" },
                    "severity": #{ "type": "string" },
                    "file": #{ "type": "string" },
                    "lines": #{ "type": "string" },
                    "smell": #{ "type": "string" },
                    "evidence": #{ "type": "string" },
                    "cost": #{ "type": "string" },
                    "treatment": #{ "type": "string" },
                    "split_into": #{ "type": "string" },
                    "behavior_to_preserve": #{ "type": "string" },
                    "tests": #{ "type": "string" },
                    "skill": #{ "type": "string" },
                },
            },
        },
    },
};

let verdict_schema = #{
    "type": "object",
    "required": ["real", "reason", "evidence"],
    "properties": #{
        "real": #{ "type": "boolean" },
        "reason": #{ "type": "string" },
        "evidence": #{ "type": "string" },
    },
};

let rules = "Repo root is /home/worxbend/Projects/instachron. ";
rules += "Read the named skill SKILL.md files under /home/worxbend/.agents/skills/ before you judge. ";
rules += "Use read_file and grep on the checkout. Do not answer from memory. ";
rules += "Do not edit, create, or format any file. Do not start servers. Do not run load tests. Do not run go test. ";
rules += "Cite path and line. Quote the type or func name you mean. ";
rules += "Line count is not a smell. A long file that changes for one reason can stay. ";
rules += "A smell is two or more reasons to change the same type or file, a boundary leak, or a copy of a model. ";
rules += "The user wants gradual splits, no god type, and DDD boundaries. Do not propose a rewrite or a new service. ";
rules += "Wire bytes that must stay: ESP32 JPGD and legacy JPGS in tcp-camera-backend, Unix frameipc for camera clients, streamproto MJPG TCP for proxy-to-proxy, HTTP multipart/x-mixed-replace for browsers. ";
rules += "IMPROVEMENTS_PLAN.md is the prior plan. Do not undo it. streamproto must stay independent of frameipc. ";
rules += "From the repo root, go test ./... runs no packages. Tests are per module. just test walks modules. CI sets GOWORK=off. A split must keep each go.mod buildable alone. ";
rules += "severity is exactly high, med, or low. high means an implementer should do this split. At most 4 high findings. At most 6 findings total. ";
rules += "id is a short slug. evidence quotes symbols you saw. treatment is the smallest refactoring-guru move, one responsibility per step. ";
rules += "split_into lists proposed files in path order. behavior_to_preserve names the func, type, or byte layout that must stay. ";
rules += "tests names the existing test file that pins that behavior, or says none. ";
rules += "If the code is already split, say so in narrative and do not file a finding. Empty findings are valid after you have read the paths. ";
rules += "No exploit steps, payloads, or scanner commands. ";

let jobs = [
    #{
        label: "ddd-architecture",
        skills: "architecture/SKILL.md, architecture-patterns/SKILL.md, architecture-review/SKILL.md, strategic-ddd/SKILL.md, grasp-knowledge/SKILL.md",
        paths: "README.md, IMPROVEMENTS_PLAN.md, go.work, docker-compose.yml, shared/, services/*/internal/app/run.go",
        focus: "Record the context map that exists today. Classify core, supporting, generic. Name language collisions such as Frame and CameraID across JPGD, frameipc, and streamproto. Ontoly is not on PATH. Do not install it. Say the architecture-review skill does not apply and review by reading code. Do not recommend more deployable services. The services are already separate processes. Recommend package boundaries inside them.",
    },
    #{
        label: "smell-recorder",
        skills: "code-perfection/SKILL.md, code-perfection/references/smells.md, refactoring-guru/SKILL.md, refactoring-guru/refactoring-guru.mini.md, clean-code-guard/SKILL.md",
        paths: "services/camera-recorder/internal/recorder/camera.go, services/camera-recorder/internal/storage/local.go, services/camera-recorder/internal/app/handler.go, services/camera-recorder/internal/app/run.go, services/camera-recorder/internal/recorder/sessions.go, services/camera-recorder/internal/encoder/ffmpeg.go, services/camera-recorder/internal/config/config.go",
        focus: "Name smells with a present maintenance cost. Propose gradual file splits for mixed types only. Camera and Local are the first places to look. Keep storage paths and segment file names stable.",
    },
    #{
        label: "smell-vision",
        skills: "code-perfection/SKILL.md, code-perfection/references/smells.md, refactoring-guru/SKILL.md, refactoring-guru/refactoring-guru.mini.md, clean-code-guard/SKILL.md",
        paths: "services/camera-web-restream-detector-api/internal/detect/detector.go, services/camera-web-restream-detector-api/internal/detect/postprocess.go, services/camera-web-restream-detector-api/internal/detect/preprocess.go, services/camera-web-restream-detector-api/internal/detect/draw.go, services/camera-web-restream-enhancer-api/internal/enhance/enhance.go, services/camera-web-restream-upscaler-api/internal/pipeline/pool.go",
        focus: "Separate model session, image prep, inference, draw, and HTTP/process wiring only where those reasons already mix in one type. Do not split a single numeric loop just to shrink a file. ONNX session lifetime must stay correct.",
    },
    #{
        label: "smell-ingest",
        skills: "code-perfection/SKILL.md, refactoring-guru/SKILL.md, refactoring-guru/refactoring-guru.mini.md, clean-code-guard/SKILL.md, code-complete/SKILL.md",
        paths: "services/tcp-camera-backend/internal/server/server.go, services/tcp-camera-backend/internal/protocol/protocol.go, services/tcp-camera-backend/internal/publisher/publisher.go, services/tcp-camera-backend/internal/app/run.go, services/camera-web-api/internal/app/run.go, services/camera-web-api/internal/rotation/rotation.go, services/camera-web-restreamer-api/internal/app/run.go, services/ffmpeg-streamer/internal/app/run.go, services/ffmpeg-streamer/internal/app/ffmpeg.go, services/ffmpeg-streamer/internal/app/feed.go, services/ffmpeg-streamer/internal/app/config.go",
        focus: "Look for god run functions and header/data clumps. Check whether restream run.go files are still copies or already call shared/livefeed. Report only the copies that remain. JPGD and JPGS parsing stays in the camera backend, not in streamproto.",
    },
    #{
        label: "smell-kernel",
        skills: "code-perfection/SKILL.md, clean-code-guard/SKILL.md, refactoring-guru/SKILL.md, strategic-ddd/SKILL.md, grasp-knowledge/SKILL.md",
        paths: "shared/streamproto/, shared/frameipc/, shared/livefeed/, shared/mjpeg/, shared/dropchan/, shared/imageutil/, shared/envconf/, shared/webui/",
        focus: "Decide what is a true shared kernel and what is a domain that leaked into shared. livefeed, streamproto, frameipc, and mjpeg must not collapse into one package. Flag types that know about cameras and HTTP and TCP at once.",
    },
    #{
        label: "construction",
        skills: "code-complete/SKILL.md",
        paths: "shared/streamproto/streamproto.go, shared/streamproto/tcpserver.go, shared/streamproto/tcpupstream.go, shared/frameipc/frameipc.go, shared/frameipc/client.go, shared/dropchan/dropchan.go, services/tcp-camera-backend/internal/server/server.go, services/tcp-camera-backend/internal/protocol/protocol.go",
        focus: "Review routine shape on the frame read and write path. Trust-boundary checks, data clumps in headers, error returns, and initialization. Do not restyle. File a finding only when a routine hides a second responsibility or drops a boundary check.",
    },
    #{
        label: "correctness",
        skills: "code-review/SKILL.md, code-review-and-quality/SKILL.md",
        paths: "services/camera-recorder/internal/storage/local.go, services/tcp-camera-backend/internal/server/server.go, services/ffmpeg-streamer/internal/app/ffmpeg.go, shared/livefeed/httpapi.go, shared/streamproto/tcpserver.go, services/camera-recorder/internal/app/handler.go",
        focus: "Evidence-backed defects only, high confidence, ordered by severity. Five axes: correctness, readability, architecture, security, performance. Skip style nits and skip a split that has no failure path. Name the input that breaks and the line that allows it.",
    },
    #{
        label: "security",
        skills: "security-and-hardening/SKILL.md, security-best-practices/SKILL.md, golang-security/SKILL.md, golang-safety/SKILL.md",
        paths: "services/camera-recorder/internal/storage/local.go, services/camera-recorder/internal/app/handler.go, shared/livefeed/httpapi.go, services/ffmpeg-streamer/internal/app/ffmpeg.go, services/camera-web-restream-detector-api/internal/detect/detector.go, docker-compose.yml, .github/workflows/ci.yml",
        focus: "Trust boundaries: file names, HTTP paths, ffmpeg arguments, bind addresses, model path, socket path. Report missing checks and the safe control. No exploit procedure, no payloads.",
    },
    #{
        label: "performance",
        skills: "performance-engineering/SKILL.md, golang-performance/SKILL.md, golang-benchmark/SKILL.md",
        paths: "services/camera-web-restream-detector-api/internal/detect/detector.go, services/camera-web-restream-enhancer-api/internal/enhance/enhance.go, shared/livefeed/hub.go, shared/livefeed/broadcaster.go, shared/dropchan/dropchan.go, shared/imageutil/jpeg.go, services/camera-web-restream-upscaler-api/internal/pipeline/pool.go",
        focus: "Hot path only: copies, locks, unbounded queues, per-frame allocations. Propose a measurement, not a rewrite. Do not start k6 or a camera. Do not claim a speedup without a number you measured. If you did not measure, say so and mark severity med or low.",
    },
    #{
        label: "frontend",
        skills: "frontend-ui-engineering/SKILL.md, frontend-design/SKILL.md, frontend-dev-guidelines/SKILL.md",
        paths: "dashboard/app.vue, dashboard/components/CameraTile.vue, dashboard/components/AppSettings.vue, dashboard/components/AppFocusPane.vue, dashboard/components/AppSidePanel.vue, dashboard/components/AppTopBar.vue, dashboard/composables/useCameras.ts, dashboard/composables/useCameraApi.ts, dashboard/types/camera.ts, dashboard/package.json",
        focus: "This UI is Nuxt and Vue, not React, MUI, or TanStack. Say that frontend-dev-guidelines mostly does not apply. Do not propose a React rewrite. Split mixed components only. Keep the visual language. Note loading, empty, and error states you can see in the code.",
    },
    #{
        label: "gof",
        skills: "gof-patterns/SKILL.md",
        paths: "shared/livefeed/, shared/streamproto/, shared/dropchan/, services/camera-recorder/internal/recorder/, services/camera-web-restream-detector-api/internal/detect/detector.go, services/camera-web-restream-upscaler-api/internal/pipeline/pool.go",
        focus: "Judge patterns already in the code. Appropriate, over-built, misapplied, or degraded. File a finding only when a pattern is why a type is hard to split, or when a pattern should not be added. Do not introduce Strategy, Factory, or extra interfaces to satisfy the review.",
    },
    #{
        label: "golang-structure",
        skills: "golang-how-to/SKILL.md, golang-project-layout/SKILL.md, golang-refactoring/SKILL.md, golang-naming/SKILL.md, golang-code-style/SKILL.md, golang-error-handling/SKILL.md, golang-concurrency/SKILL.md, golang-context/SKILL.md, golang-structs-interfaces/SKILL.md, golang-lint/SKILL.md, golang-testing/SKILL.md, golang-observability/SKILL.md",
        paths: "go.work, .github/workflows/ci.yml, justfile, services/camera-web-restream-detector-api/internal/app/run.go, services/camera-web-restream-enhancer-api/internal/app/run.go, services/camera-web-restream-upscaler-api/internal/app/run.go, services/camera-web-restreamer-api/internal/app/run.go, shared/livefeed/service.go",
        focus: "Use only the Go skills that match this repo. Skip grpc, graphql, cobra, viper, database, wire, fx, dig, and samber libraries unless the code already imports them. Propose Go package splits, not Java layers. Call out goroutine and context ownership on the frame path. Each module must keep building with GOWORK=off.",
    },
    #{
        label: "golang-deps",
        skills: "golang-dependency-management/SKILL.md, golang-continuous-integration/SKILL.md, golang-popular-libraries/SKILL.md, golang-pkg-go-dev/SKILL.md, golang-stay-updated/SKILL.md, golang-how-to/SKILL.md",
        paths: "go.work, .github/workflows/ci.yml, services/*/go.mod, shared/*/go.mod",
        focus: "Do not propose upgrades. Report a dependency only when it blocks a package split or duplicates the standard library in a way that mixes a domain. Note the GOWORK=off CI rule and per-module go.mod. If you cannot check pkg.go.dev, say so and do not invent versions or CVEs.",
    },
    #{
        label: "rust-scope",
        skills: "rust-linux-apps/SKILL.md",
        paths: "go.work, README.md",
        focus: "Confirm there is no Rust, Cargo.toml, or GTK code. Return an empty findings array. Narrative must say the skill does not authorize a port.",
    },
    #{
        label: "prior-plan",
        skills: "architecture/SKILL.md, strategic-ddd/SKILL.md",
        paths: "IMPROVEMENTS_PLAN.md, README.md, shared/streamproto/streamproto.go, shared/streamproto/tcpserver.go, shared/streamproto/tcpupstream.go, shared/livefeed/service.go, shared/frameipc/frameipc.go, shared/dropchan/dropchan.go",
        focus: "Compare the prior plan to the code. List what is already done, what drifted, and what is still open. Structural findings must not redo finished protocol work. A finding here is only a remaining gap that later split work could break.",
    },
];

phase("Review");
log("reviewers: " + jobs.len().to_string());

let review_jobs = [];
for job in jobs {
    let prompt = rules;
    prompt += "Your label is " + job.label + ". ";
    prompt += "Read these skills, then the paths: " + job.skills + ". ";
    prompt += "Paths to open: " + job.paths + ". ";
    prompt += "Focus: " + job.focus + " ";
    prompt += "Put the skill name you actually applied in each finding skill field.";
    review_jobs.push(#{
        prompt: prompt,
        label: "review:" + job.label,
        capability_mode: "read-only",
        output_schema: review_schema,
    });
}
let results = parallel(review_jobs);

let all_findings = [];
let narratives = "";
let highs = [];
let dropped = 0;
for r in results {
    if r != () && r.success && r.output != () {
        if r.output.narrative != () {
            narratives += r.output.narrative;
            narratives += "\n\n";
        }
        if r.output.findings != () {
            for f in r.output.findings {
                all_findings.push(f);
                if f.severity == "high" {
                    if highs.len() < 36 {
                        highs.push(f);
                    } else {
                        dropped += 1;
                    }
                }
            }
        }
    }
}
log("findings: " + all_findings.len().to_string() + " high queued: " + highs.len().to_string() + " high dropped: " + dropped.to_string());

phase("Verify");
let confirmed = [];
let refuted = [];
let unverified = [];
if highs.len() == 0 {
    log("no high findings to verify");
} else {
    let vjobs = [];
    for f in highs {
        let vp = "You are a skeptic. Repo /home/worxbend/Projects/instachron. Use read_file on the cited file. Do not edit anything. ";
        vp += "Set real=true only if the symbol exists and the type or file really has more than one reason to change, or the defect path is real. ";
        vp += "Set real=false if the file or symbol is wrong, the quote does not match, or the split would change JPGD, JPGS, frameipc, streamproto, or multipart bytes. ";
        vp += "Do not set real=false only because the file is short. Quote the line you read in evidence. If you cannot open the file, set real=false. ";
        vp += "Claim: ";
        vp += json_encode(f);
        vjobs.push(#{
            prompt: vp,
            label: "verify:" + f.id,
            capability_mode: "read-only",
            output_schema: verdict_schema,
        });
    }
    let verdicts = parallel(vjobs);
    let i = 0;
    for v in verdicts {
        if v != () && v.success && v.output != () && v.output.real == true && v.output.evidence != () && v.output.evidence != "" {
            confirmed.push(#{ id: highs[i].id, evidence: v.output.evidence });
        } else if v != () && v.success && v.output != () && v.output.real == false {
            let why = "";
            if v.output.reason != () {
                why = v.output.reason;
            }
            refuted.push(#{ id: highs[i].id, reason: why });
        } else {
            unverified.push(highs[i].id);
        }
        i += 1;
    }
}
log("confirmed: " + confirmed.len().to_string() + " refuted: " + refuted.len().to_string() + " unverified: " + unverified.len().to_string());

phase("Plan");
let dossier = "";
dossier += "NARRATIVES\n";
dossier += narratives;
dossier += "\nALL_FINDINGS\n";
dossier += json_encode(all_findings);
dossier += "\nCONFIRMED\n";
dossier += json_encode(confirmed);
dossier += "\nREFUTED\n";
dossier += json_encode(refuted);
dossier += "\nUNVERIFIED_HIGH_IDS\n";
dossier += json_encode(unverified);
dossier += "\nHIGH_DROPPED_COUNT\n";
dossier += dropped.to_string();

let review_prompt = "Write one markdown file and nothing else: /home/worxbend/Projects/instachron/.review/deep-review.md. ";
review_prompt += "You may create the .review directory. Do not edit Go, Vue, TS, CI, or IMPROVEMENTS_PLAN.md. ";
review_prompt += "Read /home/worxbend/.agents/skills/planning-and-task-breakdown/SKILL.md and /home/worxbend/.agents/skills/code-review-and-quality/SKILL.md. ";
review_prompt += "Re-open every confirmed finding file and quote the real funcs. The dossier is an index, not a quote source. ";
review_prompt += "This file is for a later agent who will implement the splits. Be concrete. ";
review_prompt += "Sections: How to use this file. Invariants from IMPROVEMENTS_PLAN.md and README that must stay. Context map with core, supporting, generic, and relationship names. ";
review_prompt += "Target package tree as a gradual sequence, not a big-bang move. ";
review_prompt += "Confirmed findings, one heading each: smell, evidence with path and lines, cost, steps, files to add, behavior to preserve, test command. ";
review_prompt += "Test commands are per module: cd <module> && go test ./...  or just test from the repo root. Never tell the agent to rely on go test ./... from the repo root. ";
review_prompt += "Refuted findings in an appendix with the skeptic reason. Do not turn those into tasks. ";
review_prompt += "Unverified highs in an appendix marked do not implement. ";
review_prompt += "Med and low findings as a backlog, not as tasks. ";
review_prompt += "Skill notes: rust-linux-apps does not apply if there is no Rust. architecture-review does not apply because ontoly is absent. frontend-dev-guidelines is for MUI and TanStack and this UI is Nuxt Vue. ";
review_prompt += "Go skills that do not match this repo stay unused: grpc, graphql, cobra, viper, database, wire, fx, dig, samber. ";
review_prompt += "End with risks and what this review did not run. ";
review_prompt += "\n\nDOSSIER\n";
review_prompt += dossier;

let plan_prompt = "Read /home/worxbend/Projects/instachron/.review/deep-review.md if it exists. ";
plan_prompt += "Read /home/worxbend/.agents/skills/planning-and-task-breakdown/SKILL.md and follow its task template. ";
plan_prompt += "Write only these two files: /home/worxbend/Projects/instachron/tasks/plan.md and /home/worxbend/Projects/instachron/tasks/todo.md. ";
plan_prompt += "Do not edit any other file. Do not overwrite IMPROVEMENTS_PLAN.md. Do not edit Go or Vue. ";
plan_prompt += "Tasks only for confirmed structural splits. One responsibility move per task. Size S or M, at most 5 files. ";
plan_prompt += "Each task starts with a characterization test when the current test does not pin the behavior. Then the extract. Then the same test. ";
plan_prompt += "Order: protocol and shared-kernel boundaries first, then recorder and detector god types, then other services, then dashboard. ";
plan_prompt += "A task must leave the module tests green. Verification uses cd <module> && go test ./... and, for a checkpoint, just test. CI uses GOWORK=off, so a moved package must stay inside its current module unless the task also updates that module go.mod and the Docker build. Prefer staying inside the module. ";
plan_prompt += "Checkpoint after every 2 or 3 tasks. Dependencies named. Files likely touched named. ";
plan_prompt += "Refuted and unverified items go under Open Questions, not tasks. ";
plan_prompt += "If the review file is missing, write tasks/plan.md that says the review file was missing and write no tasks. ";
plan_prompt += "\n\nDOSSIER\n";
plan_prompt += dossier;

let w1 = agent(review_prompt, #{ label: "write-review", capability_mode: "read-write" });
if w1 == () || w1.success != true {
    log("review writer failed");
}
let w2 = agent(plan_prompt, #{ label: "write-plan", capability_mode: "read-write" });
if w2 == () || w2.success != true {
    log("plan writer failed");
}

complete(#{
    review: ".review/deep-review.md",
    plan: "tasks/plan.md",
    todo: "tasks/todo.md",
    confirmed: confirmed.len(),
    refuted: refuted.len(),
});
