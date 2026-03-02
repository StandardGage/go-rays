import * as THREE from "three";
import { OrbitControls }    from "three/addons/controls/OrbitControls.js";
import { TransformControls } from "three/addons/controls/TransformControls.js";
import { OBJLoader }         from "three/addons/loaders/OBJLoader.js";

// ─── State ────────────────────────────────────────────────────────────────────

let canvas, ctx;
let tilesCompleted = 0;
let totalTiles = 0;
let rendering = false;
let paused = false;
let zoomScale = 1;

let sceneObjects = [];

// ─── Undo / Redo stack ────────────────────────────────────────────────────────

const undoStack = [];
const redoStack = [];
const MAX_UNDO  = 50;

function pushUndo() {
    undoStack.push(JSON.parse(JSON.stringify(sceneObjects)));
    if (undoStack.length > MAX_UNDO) undoStack.shift();
    redoStack.length = 0; // any new action clears redo history
}

async function undo() {
    if (undoStack.length === 0) return;
    redoStack.push(JSON.parse(JSON.stringify(sceneObjects)));
    sceneObjects = undoStack.pop();
    await window.go.main.App.ReplaceScene(sceneObjects);
    renderObjectList();
    syncViewport3D();
}

async function redo() {
    if (redoStack.length === 0) return;
    undoStack.push(JSON.parse(JSON.stringify(sceneObjects)));
    sceneObjects = redoStack.pop();
    await window.go.main.App.ReplaceScene(sceneObjects);
    renderObjectList();
    syncViewport3D();
}

// ─── Viewport state ───────────────────────────────────────────────────────────

let vpScene, vpCamera, vpRenderer, vpControls, vpTransformControls;
let vpGrid     = null;
let vpGridSize = -1;
const vpMeshes = new Map(); // def.id → THREE.Mesh
let selectedId = null;
let isTransforming = false;
let vpTransformMode = "translate";
let vpReady = false;

// ─── Init ─────────────────────────────────────────────────────────────────────

document.addEventListener("DOMContentLoaded", async () => {
    canvas = document.getElementById("render-canvas");
    ctx = canvas.getContext("2d");

    window.runtime.EventsOn("tile:complete",   onTileComplete);
    window.runtime.EventsOn("render:complete", onRenderComplete);
    window.runtime.EventsOn("render:error",    onRenderError);

    document.addEventListener("click", (e) => {
        if (!e.target.closest(".add-object-wrapper")) {
            document.getElementById("add-menu").style.display    = "none";
            document.getElementById("preset-menu").style.display = "none";
        }
    });

    // Scroll-to-zoom only on the render pane
    document.getElementById("render-pane").addEventListener("wheel", (e) => {
        e.preventDefault();
        const factor = e.deltaY < 0 ? 1.1 : 1 / 1.1;
        zoomScale = Math.max(0.1, Math.min(10, zoomScale * factor));
        applyCanvasZoom();
    }, { passive: false });

    // Sidebar camera inputs → update viewport camera
    ["cam-from-x","cam-from-y","cam-from-z","cam-at-x","cam-at-y","cam-at-z","cam-fov"].forEach(id => {
        document.getElementById(id).addEventListener("change", applyRenderCameraToViewport);
    });

    initViewport();
    initPaneDivider();
    initKeyboardShortcuts();

    setTimeout(() => resizeViewport(), 0);

    await loadSceneState();
});

// ─── Pane divider ─────────────────────────────────────────────────────────────

function initPaneDivider() {
    const divider      = document.getElementById("pane-divider");
    const renderPane   = document.getElementById("render-pane");
    const viewportPane = document.getElementById("viewport-pane");
    let dragging = false, startX = 0, startRenderW = 0;

    divider.addEventListener("mousedown", (e) => {
        dragging = true;
        startX = e.clientX;
        startRenderW = renderPane.offsetWidth;
        divider.classList.add("dragging");
        e.preventDefault();
    });

    document.addEventListener("mousemove", (e) => {
        if (!dragging) return;
        const container = document.getElementById("canvas-container");
        const available = container.clientWidth - divider.offsetWidth;
        const newW = Math.max(120, Math.min(available - 120, startRenderW + (e.clientX - startX)));
        renderPane.style.flex  = "none";
        renderPane.style.width = newW + "px";
        viewportPane.style.flex  = "1";
        viewportPane.style.width = "";
        resizeViewport();
    });

    document.addEventListener("mouseup", () => {
        if (dragging) { dragging = false; divider.classList.remove("dragging"); }
    });
}

// ─── 3D Viewport init ─────────────────────────────────────────────────────────

function initViewport() {
    const vpCanvas = document.getElementById("viewport-canvas");
    const pane     = document.getElementById("viewport-pane");
    const toolbar  = document.getElementById("viewport-toolbar");

    vpScene = new THREE.Scene();
    vpScene.background = new THREE.Color(0x0a0a18);

    // Lighting
    vpScene.add(new THREE.AmbientLight(0xffffff, 0.65));
    const sun = new THREE.DirectionalLight(0xffffff, 0.8);
    sun.position.set(6, 12, 8);
    vpScene.add(sun);

    // Camera
    const w = Math.max(pane.clientWidth, 400);
    const h = Math.max(pane.clientHeight - toolbar.offsetHeight, 300);
    vpCamera = new THREE.PerspectiveCamera(55, w / h, 0.001, 500000);
    vpCamera.position.set(-3, 1.2, -6);

    // Renderer
    vpRenderer = new THREE.WebGLRenderer({ canvas: vpCanvas, antialias: true });
    vpRenderer.setPixelRatio(window.devicePixelRatio);
    vpRenderer.setSize(w, h);

    // Orbit controls
    vpControls = new OrbitControls(vpCamera, vpCanvas);
    vpControls.target.set(0, 0.9, 0);
    vpControls.enableDamping = true;
    vpControls.dampingFactor = 0.08;
    vpControls.update();

    updateGridScale();

    // Sync sidebar camera inputs when orbit ends
    vpControls.addEventListener("end", () => {
        document.getElementById("cam-from-x").value = +vpCamera.position.x.toFixed(3);
        document.getElementById("cam-from-y").value = +vpCamera.position.y.toFixed(3);
        document.getElementById("cam-from-z").value = +vpCamera.position.z.toFixed(3);
        document.getElementById("cam-at-x").value   = +vpControls.target.x.toFixed(3);
        document.getElementById("cam-at-y").value   = +vpControls.target.y.toFixed(3);
        document.getElementById("cam-at-z").value   = +vpControls.target.z.toFixed(3);
        updateGridScale();
    });

    // Transform controls (gizmo)
    vpTransformControls = new TransformControls(vpCamera, vpCanvas);
    vpTransformControls.setMode("translate");
    vpTransformControls.setSpace("world");
    vpScene.add(vpTransformControls.getHelper());

    vpTransformControls.addEventListener("dragging-changed", (e) => {
        vpControls.enabled = !e.value;
        isTransforming = e.value;
        if (e.value) {
            pushUndo();
        } else {
            const mesh = vpTransformControls.object;
            if (mesh) {
                const def = sceneObjects.find(o => o.id === mesh.userData.defId);
                if (def) {
                    if (def.type === "triangle" && vpTransformMode === "scale") {
                        rebuildMeshForDef(def);
                    }
                    window.go.main.App.UpdateObject(def)
                        .catch(e => console.error("UpdateObject (drag-end):", e));
                }
            }
        }
    });

    vpTransformControls.addEventListener("objectChange", () => {
        const mesh = vpTransformControls.object;
        if (!mesh) return;
        const id  = mesh.userData.defId;
        const def = sceneObjects.find(o => o.id === id);
        if (!def) return;

        if (def.type === "triangle") {
            const posAttr = mesh.geometry.attributes.position;
            for (let i = 0; i < 3; i++) {
                const v = new THREE.Vector3(
                    posAttr.getX(i), posAttr.getY(i), posAttr.getZ(i)
                );
                v.multiply(mesh.scale);
                v.applyEuler(mesh.rotation);
                v.add(mesh.position);
                def.vertices[i][0] = v.x;
                def.vertices[i][1] = v.y;
                def.vertices[i][2] = v.z;
            }
        } else if (vpTransformMode === "scale") {
            if (!Array.isArray(def.scale)) def.scale = [1, 1, 1];
            def.scale[0] = mesh.scale.x;
            def.scale[1] = mesh.scale.y;
            def.scale[2] = mesh.scale.z;
        } else {
            def.position[0] = mesh.position.x;
            def.position[1] = mesh.position.y;
            def.position[2] = mesh.position.z;

            if (vpTransformMode === "rotate") {
                def.rotation[0] = THREE.MathUtils.radToDeg(mesh.rotation.x);
                def.rotation[1] = THREE.MathUtils.radToDeg(mesh.rotation.y);
                def.rotation[2] = THREE.MathUtils.radToDeg(mesh.rotation.z);
            }
        }

        updateCardInputs(id, def);
    });

    const raycaster = new THREE.Raycaster();
    let pickPointerDown = null;
    vpCanvas.addEventListener("pointerdown", (e) => {
        if (e.button !== 0) return;
        pickPointerDown = { x: e.clientX, y: e.clientY, t: Date.now() };
    });
    vpCanvas.addEventListener("pointerup", (e) => {
        if (!pickPointerDown || isTransforming) { pickPointerDown = null; return; }
        const dx = e.clientX - pickPointerDown.x;
        const dy = e.clientY - pickPointerDown.y;
        const dt = Date.now() - pickPointerDown.t;
        pickPointerDown = null;
        if (Math.sqrt(dx * dx + dy * dy) > 5 || dt > 300) return; // was a drag
        const rect = vpCanvas.getBoundingClientRect();
        const x =  ((e.clientX - rect.left) / rect.width)  * 2 - 1;
        const y = -((e.clientY - rect.top)  / rect.height) * 2 + 1;
        raycaster.setFromCamera({ x, y }, vpCamera);
        const hits = raycaster.intersectObjects([...vpMeshes.values()], false);
        selectObject(hits.length > 0 ? hits[0].object.userData.defId : null);
    });

    // Toolbar buttons
    document.getElementById("vp-translate-btn").addEventListener("click", () => setVpMode("translate"));
    document.getElementById("vp-rotate-btn").addEventListener("click",    () => setVpMode("rotate"));
    document.getElementById("vp-scale-btn").addEventListener("click",     () => setVpMode("scale"));
    document.getElementById("vp-deselect-btn").addEventListener("click",  () => selectObject(null));

    const TRANS_SNAP  = 0.5;
    const ROT_SNAP    = Math.PI / 12; // 15°
    const SCALE_SNAP  = 0.25;
    const snapIndicator = document.getElementById("snap-indicator");

    document.addEventListener("keydown", (ev) => {
        if (ev.key === "Shift" && !ev.repeat) {
            vpTransformControls.translationSnap = TRANS_SNAP;
            vpTransformControls.rotationSnap    = ROT_SNAP;
            vpTransformControls.scaleSnap       = SCALE_SNAP;
            snapIndicator.style.display = "inline";
        }
    });
    document.addEventListener("keyup", (ev) => {
        if (ev.key === "Shift") {
            vpTransformControls.translationSnap = null;
            vpTransformControls.rotationSnap    = null;
            vpTransformControls.scaleSnap       = null;
            snapIndicator.style.display = "none";
        }
    });

    // Keep renderer sized to the pane
    new ResizeObserver(() => resizeViewport()).observe(pane);

    vpReady = true;

    // Render loop
    (function vpAnimate() {
        requestAnimationFrame(vpAnimate);
        vpControls.update();
        vpRenderer.render(vpScene, vpCamera);
    })();
}

function resizeViewport() {
    if (!vpRenderer) return;
    const pane    = document.getElementById("viewport-pane");
    const toolbar = document.getElementById("viewport-toolbar");
    const w = pane.clientWidth;
    const h = pane.clientHeight - toolbar.offsetHeight;
    if (w <= 0 || h <= 0) return;
    vpRenderer.setSize(w, h);
    vpCamera.aspect = w / h;
    vpCamera.updateProjectionMatrix();
}

function setVpMode(mode) {
    vpTransformMode = mode;
    vpTransformControls.setMode(mode);
    document.getElementById("vp-translate-btn").classList.toggle("active", mode === "translate");
    document.getElementById("vp-rotate-btn").classList.toggle("active",    mode === "rotate");
    document.getElementById("vp-scale-btn").classList.toggle("active",     mode === "scale");
}

// ─── Adaptive grid ────────────────────────────────────────────────────────────

function updateGridScale() {
    if (!vpCamera || !vpControls || !vpScene) return;
    const dist = vpCamera.position.distanceTo(vpControls.target);
    // Snap to nearest power-of-10 that covers 3x the camera distance
    const exp  = Math.ceil(Math.log10(Math.max(dist * 3, 1)));
    const size = Math.pow(10, exp);
    if (size === vpGridSize) return;
    vpGridSize = size;
    if (vpGrid) vpScene.remove(vpGrid);
    vpGrid = new THREE.GridHelper(size, 20, 0x1a1a30, 0x141428);
    vpScene.add(vpGrid);
}

// ─── Viewport scene sync ──────────────────────────────────────────────────────

function syncViewport3D() {
    if (!vpReady) return;
    vpTransformControls.detach();
    vpMeshes.forEach(mesh => vpScene.remove(mesh));
    vpMeshes.clear();

    for (const def of sceneObjects) {
        const mesh = buildMeshForDef(def);
        if (mesh) {
            vpScene.add(mesh);
            vpMeshes.set(def.id, mesh);
        }
        if (def.type === "obj") loadAndAddOBJMesh(def);
    }

    if (selectedId && vpMeshes.has(selectedId)) {
        setMeshSelected(vpMeshes.get(selectedId), true);
        vpTransformControls.attach(vpMeshes.get(selectedId));
    } else {
        selectedId = null;
        document.querySelectorAll(".obj-card").forEach(c => c.classList.remove("vp-selected"));
        document.getElementById("vp-deselect-btn").style.display = "none";
    }
}

function addMeshForDef(def) {
    if (!vpReady) return;
    const mesh = buildMeshForDef(def);
    if (mesh) { vpScene.add(mesh); vpMeshes.set(def.id, mesh); }
    if (def.type === "obj") loadAndAddOBJMesh(def);
}

function removeMeshById(id) {
    if (!vpReady) return;
    const mesh = vpMeshes.get(id);
    if (!mesh) return;
    if (selectedId === id) {
        vpTransformControls.detach();
        selectedId = null;
        document.getElementById("vp-deselect-btn").style.display = "none";
    }
    vpScene.remove(mesh);
    vpMeshes.delete(id);
}

function rebuildMeshForDef(def) {
    if (!vpReady) return;
    const wasSelected = selectedId === def.id;
    removeMeshById(def.id);
    addMeshForDef(def);
    if (wasSelected && vpMeshes.has(def.id)) {
        const mesh = vpMeshes.get(def.id);
        setMeshSelected(mesh, true);
        vpTransformControls.attach(mesh);
    }
}

function getScale(def) {
    const s = def.scale;
    if (Array.isArray(s)) return [s[0] || 1, s[1] || 1, s[2] || 1];
    const u = s || 1;
    return [u, u, u];
}

function buildMeshForDef(def) {
    const pos = def.position || [0, 0, 0];
    const rot = def.rotation || [0, 0, 0];
    const [sx, sy, sz] = getScale(def);

    let geometry;
    let useFlatPlane = false;
    let meshPosOverride = null;

    switch (def.type) {
        case "sphere": {
            geometry = new THREE.SphereGeometry(def.radius || 0.5, 28, 18);
            break;
        }
        case "box": {
            const dim = def.size || [1, 1, 1];
            geometry = new THREE.BoxGeometry(dim[0], dim[1], dim[2]);
            geometry.translate(dim[0] / 2, dim[1] / 2, dim[2] / 2);
            break;
        }
        case "plane": {
            geometry = new THREE.PlaneGeometry(200, 200);
            useFlatPlane = true;
            break;
        }
        case "rect": {
            const sz_ = def.size || [1, 0, 1];
            const w = sz_[0], h = sz_[2];
            geometry = new THREE.PlaneGeometry(w, h);
            geometry.translate(w / 2, -h / 2, 0);
            useFlatPlane = true;
            break;
        }
        case "triangle": {
            const vv = def.vertices || [[0,0,0],[1,0,0],[0,1,0]];
            const cx = (vv[0][0] + vv[1][0] + vv[2][0]) / 3;
            const cy = (vv[0][1] + vv[1][1] + vv[2][1]) / 3;
            const cz = (vv[0][2] + vv[1][2] + vv[2][2]) / 3;
            geometry = new THREE.BufferGeometry();
            geometry.setAttribute("position", new THREE.BufferAttribute(new Float32Array([
                vv[0][0]-cx, vv[0][1]-cy, vv[0][2]-cz,
                vv[1][0]-cx, vv[1][1]-cy, vv[1][2]-cz,
                vv[2][0]-cx, vv[2][1]-cy, vv[2][2]-cz,
            ]), 3));
            geometry.computeVertexNormals();
            meshPosOverride = [cx, cy, cz];
            break;
        }
        case "obj": {
            geometry = new THREE.SphereGeometry(0.05, 6, 4);
            break;
        }
        default:
            return null;
    }

    const mat  = buildVpMaterial(def, false);
    const mesh = new THREE.Mesh(geometry, mat);

    const meshPos = meshPosOverride || pos;
    mesh.position.set(meshPos[0], meshPos[1], meshPos[2]);

    if (!meshPosOverride) {
        mesh.scale.set(sx, sy, sz);
        const rx = THREE.MathUtils.degToRad(rot[0]);
        const ry = THREE.MathUtils.degToRad(rot[1]);
        const rz = THREE.MathUtils.degToRad(rot[2]);
        if (useFlatPlane) {
            const baseRot = new THREE.Matrix4().makeRotationX(-Math.PI / 2);
            const goMat   = new THREE.Matrix4().makeRotationFromEuler(new THREE.Euler(rx, ry, rz, "XYZ"));
            mesh.setRotationFromMatrix(new THREE.Matrix4().multiplyMatrices(goMat, baseRot));
        } else {
            mesh.rotation.set(rx, ry, rz);
        }
    }

    mesh.userData.defId   = def.id;
    mesh.userData.defType = def.type;
    return mesh;
}

function getVpColor(def) {
    const mat = def.material || {};
    if (mat.type === "dielectric") return new THREE.Color(0.5, 0.8, 1.0);
    const c = mat.color || [0.5, 0.5, 0.5];
    return new THREE.Color(Math.min(1, c[0]), Math.min(1, c[1]), Math.min(1, c[2]));
}

function buildVpMaterial(def, selected) {
    const color   = getVpColor(def);
    const emissive = selected ? new THREE.Color(0.12, 0.08, 0.0) : new THREE.Color(0, 0, 0);
    const mat      = def.material || {};
    const flat     = def.type === "plane" || def.type === "rect" || def.type === "triangle";

    if (mat.type === "dielectric") {
        return new THREE.MeshLambertMaterial({
            color, transparent: true, opacity: 0.35, side: THREE.DoubleSide, emissive,
        });
    }
    return new THREE.MeshLambertMaterial({
        color,
        side: flat ? THREE.DoubleSide : THREE.FrontSide,
        emissive,
    });
}

function setMeshSelected(mesh, selected) {
    if (!mesh || !mesh.material || !mesh.material.emissive) return;
    if (mesh.userData.defType === "obj") return;
    mesh.material.emissive.copy(
        selected ? new THREE.Color(0.12, 0.08, 0.0) : new THREE.Color(0, 0, 0)
    );
}

// ─── OBJ async loading ────────────────────────────────────────────────────────

async function loadAndAddOBJMesh(def) {
    try {
        const content = await window.go.main.App.GetOBJContent(def.id);
        if (!content) return;

        const group = new OBJLoader().parse(content);
        const geo   = normalizeOBJGeometry(group);
        if (!geo) return;

        const [sx, sy, sz] = getScale(def);
        const pos = def.position || [0, 0, 0];
        const rot = def.rotation || [0, 0, 0];

        const mesh = new THREE.Mesh(geo, buildVpMaterial(def, selectedId === def.id));
        mesh.position.set(pos[0], pos[1], pos[2]);
        mesh.rotation.set(
            THREE.MathUtils.degToRad(rot[0]),
            THREE.MathUtils.degToRad(rot[1]),
            THREE.MathUtils.degToRad(rot[2])
        );
        mesh.scale.set(sx, sy, sz);
        mesh.userData.defId   = def.id;
        mesh.userData.defType = def.type;

        const old = vpMeshes.get(def.id);
        if (old) vpScene.remove(old);
        vpMeshes.set(def.id, mesh);
        vpScene.add(mesh);

        if (selectedId === def.id) {
            setMeshSelected(mesh, true);
            vpTransformControls.attach(mesh);
        }
    } catch (e) {
        console.error("OBJ viewport load failed:", e);
    }
}

function normalizeOBJGeometry(group) {
    const allPositions = [];

    group.traverse(child => {
        if (!child.isMesh) return;
        const geo     = child.geometry;
        const posAttr = geo.attributes.position;
        if (!posAttr) return;

        if (geo.index) {
            const idx = geo.index.array;
            for (let i = 0; i < idx.length; i++) {
                const j = idx[i];
                allPositions.push(posAttr.getX(j), posAttr.getY(j), posAttr.getZ(j));
            }
        } else {
            for (let i = 0; i < posAttr.count; i++) {
                allPositions.push(posAttr.getX(i), posAttr.getY(i), posAttr.getZ(i));
            }
        }
    });

    if (allPositions.length < 9) return null;

    let mnX = Infinity, mnY = Infinity, mnZ = Infinity;
    let mxX = -Infinity, mxY = -Infinity, mxZ = -Infinity;
    for (let i = 0; i < allPositions.length; i += 3) {
        if (allPositions[i]   < mnX) mnX = allPositions[i];
        if (allPositions[i+1] < mnY) mnY = allPositions[i+1];
        if (allPositions[i+2] < mnZ) mnZ = allPositions[i+2];
        if (allPositions[i]   > mxX) mxX = allPositions[i];
        if (allPositions[i+1] > mxY) mxY = allPositions[i+1];
        if (allPositions[i+2] > mxZ) mxZ = allPositions[i+2];
    }

    const cx = (mnX + mxX) / 2;
    const cy = (mnY + mxY) / 2;
    const cz = (mnZ + mxZ) / 2;
    const extent = Math.max(mxX - mnX, mxY - mnY, mxZ - mnZ, 1e-9);
    const inv    = 1 / extent;

    const normalized = new Float32Array(allPositions.length);
    for (let i = 0; i < allPositions.length; i += 3) {
        normalized[i]   = (allPositions[i]   - cx) * inv;
        normalized[i+1] = (allPositions[i+1] - cy) * inv;
        normalized[i+2] = (allPositions[i+2] - cz) * inv;
    }

    const geo = new THREE.BufferGeometry();
    geo.setAttribute("position", new THREE.BufferAttribute(normalized, 3));
    geo.computeVertexNormals();
    return geo;
}

// ─── Object selection ─────────────────────────────────────────────────────────

function selectObject(id) {
    if (selectedId !== null) {
        const prev = vpMeshes.get(selectedId);
        if (prev) setMeshSelected(prev, false);
        const prevCard = document.querySelector(`.obj-card[data-id="${selectedId}"]`);
        if (prevCard) prevCard.classList.remove("vp-selected");
        vpTransformControls.detach();
    }

    selectedId = id;
    document.getElementById("vp-deselect-btn").style.display = id !== null ? "inline-block" : "none";

    if (id === null) return;

    const mesh = vpMeshes.get(id);
    if (mesh) {
        setMeshSelected(mesh, true);
        vpTransformControls.attach(mesh);
    }

    const card = document.querySelector(`.obj-card[data-id="${id}"]`);
    if (card) {
        card.classList.add("vp-selected");
        if (!card.classList.contains("expanded")) toggleCard(card);
        card.scrollIntoView({ behavior: "smooth", block: "nearest" });
    }
}

function updateCardInputs(id, def) {
    const card = document.querySelector(`.obj-card[data-id="${id}"]`);
    if (!card) return;
    card.querySelectorAll(".card-input[data-field]").forEach(input => {
        switch (input.dataset.field) {
            case "pos0": input.value = +def.position[0].toFixed(3); break;
            case "pos1": input.value = +def.position[1].toFixed(3); break;
            case "pos2": input.value = +def.position[2].toFixed(3); break;
            case "rot0": input.value = +def.rotation[0].toFixed(2); break;
            case "rot1": input.value = +def.rotation[1].toFixed(2); break;
            case "rot2": input.value = +def.rotation[2].toFixed(2); break;
            case "scale0": { const s = def.scale; input.value = +(Array.isArray(s)?s[0]:s||1).toFixed(3); break; }
            case "scale1": { const s = def.scale; input.value = +(Array.isArray(s)?s[1]:s||1).toFixed(3); break; }
            case "scale2": { const s = def.scale; input.value = +(Array.isArray(s)?s[2]:s||1).toFixed(3); break; }
            case "v0x": if (def.vertices) input.value = +def.vertices[0][0].toFixed(3); break;
            case "v0y": if (def.vertices) input.value = +def.vertices[0][1].toFixed(3); break;
            case "v0z": if (def.vertices) input.value = +def.vertices[0][2].toFixed(3); break;
            case "v1x": if (def.vertices) input.value = +def.vertices[1][0].toFixed(3); break;
            case "v1y": if (def.vertices) input.value = +def.vertices[1][1].toFixed(3); break;
            case "v1z": if (def.vertices) input.value = +def.vertices[1][2].toFixed(3); break;
            case "v2x": if (def.vertices) input.value = +def.vertices[2][0].toFixed(3); break;
            case "v2y": if (def.vertices) input.value = +def.vertices[2][1].toFixed(3); break;
            case "v2z": if (def.vertices) input.value = +def.vertices[2][2].toFixed(3); break;
        }
    });
}

// ─── Camera sync ──────────────────────────────────────────────────────────────

function applyRenderCameraToViewport() {
    if (!vpCamera || !vpControls) return;
    const fx  = parseFloat(document.getElementById("cam-from-x").value) || 0;
    const fy  = parseFloat(document.getElementById("cam-from-y").value) || 0;
    const fz  = parseFloat(document.getElementById("cam-from-z").value) || 0;
    const ax  = parseFloat(document.getElementById("cam-at-x").value)   || 0;
    const ay  = parseFloat(document.getElementById("cam-at-y").value)   || 0;
    const az  = parseFloat(document.getElementById("cam-at-z").value)   || 0;
    const fov = parseFloat(document.getElementById("cam-fov").value)    || 55;
    vpCamera.position.set(fx, fy, fz);
    vpControls.target.set(ax, ay, az);
    vpCamera.fov = fov;
    vpCamera.updateProjectionMatrix();
    vpControls.update();
    updateGridScale();
}

// ─── Keyboard shortcuts ───────────────────────────────────────────────────────

function initKeyboardShortcuts() {
    document.addEventListener("keydown", (e) => {
        if (e.target.tagName === "INPUT" || e.target.tagName === "SELECT" || e.target.isContentEditable) return;
        if ((e.ctrlKey || e.metaKey) && e.shiftKey && (e.key === "z" || e.key === "Z")) {
            e.preventDefault();
            redo();
            return;
        }
        if ((e.ctrlKey || e.metaKey) && !e.shiftKey && (e.key === "z" || e.key === "Z")) {
            e.preventDefault();
            undo();
            return;
        }
        if (e.key === "g" || e.key === "G") setVpMode("translate");
        if (e.key === "r" || e.key === "R") setVpMode("rotate");
        if (e.key === "s" || e.key === "S") setVpMode("scale");
        if (e.key === "Escape") selectObject(null);
        if ((e.key === "Delete" || e.key === "Backspace") && selectedId) removeObject(selectedId);
    });
}

// ─── Scene state ──────────────────────────────────────────────────────────────

async function loadSceneState() {
    try {
        const [objects, env] = await Promise.all([
            window.go.main.App.GetSceneObjects(),
            window.go.main.App.GetEnvironment(),
        ]);
        sceneObjects = objects || [];
        document.getElementById("env-select").value = env || "sky_default";
        renderObjectList();
        syncViewport3D();
        applyRenderCameraToViewport();
    } catch (e) {
        console.error("Failed to load scene state:", e);
    }
}

// ─── Environment ──────────────────────────────────────────────────────────────

async function setEnvironment(env) {
    await window.go.main.App.SetEnvironment(env);
}

// ─── Preset Scenes ────────────────────────────────────────────────────────────

function togglePresetMenu() {
    const menu = document.getElementById("preset-menu");
    document.getElementById("add-menu").style.display = "none";
    menu.style.display = menu.style.display === "none" ? "block" : "none";
}

async function loadPreset(name) {
    document.getElementById("preset-menu").style.display = "none";
    try {
        const result = await window.go.main.App.LoadPreset(name);
        sceneObjects = result.objects || [];

        document.getElementById("env-select").value = result.environment || "sky_default";

        if (result.camera) {
            const c = result.camera;
            document.getElementById("cam-from-x").value = c.from[0];
            document.getElementById("cam-from-y").value = c.from[1];
            document.getElementById("cam-from-z").value = c.from[2];
            document.getElementById("cam-at-x").value   = c.at[0];
            document.getElementById("cam-at-y").value   = c.at[1];
            document.getElementById("cam-at-z").value   = c.at[2];
            document.getElementById("cam-fov").value    = c.fov;
        }

        renderObjectList();
        syncViewport3D();
        applyRenderCameraToViewport();
    } catch (e) {
        console.error("Failed to load preset:", e);
    }
}

// ─── Add Object Menu ──────────────────────────────────────────────────────────

function toggleAddMenu() {
    const menu = document.getElementById("add-menu");
    document.getElementById("preset-menu").style.display = "none";
    menu.style.display = menu.style.display === "none" ? "block" : "none";
}

async function addBuiltinObject(type) {
    document.getElementById("add-menu").style.display = "none";
    try {
        pushUndo();
        const def = await window.go.main.App.AddBuiltinObject(type);
        sceneObjects.push(def);
        appendObjectCard(def);
        addMeshForDef(def);
        selectObject(def.id);
    } catch (e) {
        console.error("Failed to add object:", e);
    }
}

async function loadObjFile() {
    document.getElementById("add-menu").style.display = "none";
    try {
        const def = await window.go.main.App.OpenAndAddObjFile();
        if (def && def.id) {
            pushUndo();
            sceneObjects.push(def);
            appendObjectCard(def);
            addMeshForDef(def);
            selectObject(def.id);
        }
    } catch (e) {
        if (e && !String(e).includes("cancelled")) console.error("Failed to load OBJ:", e);
    }
}

// ─── Object List Rendering ────────────────────────────────────────────────────

function renderObjectList() {
    const list = document.getElementById("object-list");
    list.innerHTML = "";
    for (const def of sceneObjects) appendObjectCard(def);
}

function appendObjectCard(def) {
    document.getElementById("object-list").appendChild(buildObjectCard(def));
}

function buildObjectCard(def) {
    const card = document.createElement("div");
    card.className  = "obj-card";
    card.dataset.id = def.id;

    const header = document.createElement("div");
    header.className = "obj-card-header";
    header.innerHTML = `
        <span class="obj-toggle">▶</span>
        <span class="obj-type-badge obj-type-${def.type}">${def.type}</span>
        <span class="obj-name" contenteditable="true" spellcheck="false">${escHtml(def.name)}</span>
        <button class="obj-dupe" title="Duplicate">⧉</button>
        <button class="obj-remove" title="Remove">×</button>
    `;
    header.querySelector(".obj-dupe").addEventListener("click", (e) => {
        e.stopPropagation();
        duplicateObject(def.id);
    });
    header.querySelector(".obj-remove").addEventListener("click", (e) => {
        e.stopPropagation();
        removeObject(def.id);
    });
    header.addEventListener("click", () => toggleCard(card));

    const nameEl = header.querySelector(".obj-name");
    nameEl.addEventListener("click", e => e.stopPropagation());
    nameEl.addEventListener("keydown", (e) => {
        e.stopPropagation();
        if (e.key === "Enter") { e.preventDefault(); nameEl.blur(); }
        if (e.key === "Escape") {
            const d = sceneObjects.find(o => o.id === def.id);
            nameEl.textContent = (d || def).name;
            nameEl.blur();
        }
    });
    nameEl.addEventListener("blur", () => {
        const d = sceneObjects.find(o => o.id === def.id);
        if (!d) return;
        const newName = nameEl.textContent.trim() || d.name;
        d.name = newName;
        nameEl.textContent = newName;
        window.go.main.App.UpdateObject(d).catch(e => console.error("Rename failed:", e));
    });

    card.appendChild(header);

    const body = document.createElement("div");
    body.className = "obj-body";
    body.innerHTML = buildCardBodyHTML(def);
    card.appendChild(body);

    wireCardInputs(card, def);
    return card;
}

function buildCardBodyHTML(def) {
    const mat      = def.material || {};
    const matType  = mat.type || "lambertian";
    const matColor = rgbToHex(mat.color || [0.5, 0.5, 0.5]);

    if (def.type === "triangle") {
        const vv = def.vertices || [[0,0,0],[1,0,0],[0,1,0]];
        return `
            <div class="card-section-label">Vertices</div>
            ${[0,1,2].map(i => `
            <div class="prop-stack">
                <span class="prop-label">V${i}</span>
                <div class="xyz-row">
                    <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="v${i}x" type="number" value="${vv[i][0]}" step="0.1"></div>
                    <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="v${i}y" type="number" value="${vv[i][1]}" step="0.1"></div>
                    <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="v${i}z" type="number" value="${vv[i][2]}" step="0.1"></div>
                </div>
            </div>`).join("")}
            <div class="card-section-label">Material</div>
            <div class="prop-row">
                <label>Type</label>
                <select class="card-input mat-input" data-mat="type">
                    <option value="lambertian" ${matType==="lambertian"?"selected":""}>Lambertian</option>
                    <option value="metal"      ${matType==="metal"?"selected":""}>Metal</option>
                    <option value="dielectric" ${matType==="dielectric"?"selected":""}>Dielectric</option>
                    <option value="emissive"   ${matType==="emissive"?"selected":""}>Emissive</option>
                </select>
            </div>
            <div class="mat-params">${buildMatParamsHTML(matType, matColor, mat)}</div>
        `;
    }

    let typeSpecific = "";
    if (def.type === "sphere") {
        typeSpecific = `
            <div class="prop-row">
                <label>Radius</label>
                <input class="card-input" data-field="radius" type="number" value="${def.radius || 0.5}" step="0.1" min="0.01">
            </div>`;
    } else if (def.type === "box") {
        typeSpecific = `
            <div class="prop-stack">
                <span class="prop-label">Size</span>
                <div class="xyz-row">
                    <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="size0" type="number" value="${(def.size||[1,1,1])[0]}" step="0.1" min="0.01"></div>
                    <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="size1" type="number" value="${(def.size||[1,1,1])[1]}" step="0.1" min="0.01"></div>
                    <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="size2" type="number" value="${(def.size||[1,1,1])[2]}" step="0.1" min="0.01"></div>
                </div>
            </div>`;
    } else if (def.type === "rect") {
        typeSpecific = `
            <div class="prop-stack">
                <span class="prop-label">Size</span>
                <div class="xyz-row">
                    <div class="xyz-field"><span class="xyz-axis">W</span><input class="card-input" data-field="size0" type="number" value="${(def.size||[1,0,1])[0]}" step="0.1" min="0.01"></div>
                    <div class="xyz-field"><span class="xyz-axis">H</span><input class="card-input" data-field="size2" type="number" value="${(def.size||[1,0,1])[2]}" step="0.1" min="0.01"></div>
                </div>
            </div>`;
    } else if (def.type === "obj") {
        typeSpecific = `
            <div class="prop-row">
                <label>Smooth Shading</label>
                <input class="card-input" data-field="smoothShading" type="checkbox" ${def.smoothShading ? "checked" : ""}>
            </div>`;
    }

    return `
        <div class="card-section-label">Transform</div>
        <div class="prop-stack">
            <span class="prop-label">Position</span>
            <div class="xyz-row">
                <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="pos0" type="number" value="${(def.position||[0,0,0])[0]}" step="0.1"></div>
                <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="pos1" type="number" value="${(def.position||[0,0,0])[1]}" step="0.1"></div>
                <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="pos2" type="number" value="${(def.position||[0,0,0])[2]}" step="0.1"></div>
            </div>
        </div>
        <div class="prop-stack">
            <span class="prop-label">Rotation (degrees)</span>
            <div class="xyz-row">
                <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="rot0" type="number" value="${(def.rotation||[0,0,0])[0]}" step="5"></div>
                <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="rot1" type="number" value="${(def.rotation||[0,0,0])[1]}" step="5"></div>
                <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="rot2" type="number" value="${(def.rotation||[0,0,0])[2]}" step="5"></div>
            </div>
        </div>
        <div class="prop-stack">
            <span class="prop-label">Scale</span>
            <div class="xyz-row">
                <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="scale0" type="number" value="${(Array.isArray(def.scale)?def.scale[0]:def.scale)||1}" step="0.1" min="0.001"></div>
                <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="scale1" type="number" value="${(Array.isArray(def.scale)?def.scale[1]:def.scale)||1}" step="0.1" min="0.001"></div>
                <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="scale2" type="number" value="${(Array.isArray(def.scale)?def.scale[2]:def.scale)||1}" step="0.1" min="0.001"></div>
            </div>
        </div>
        ${typeSpecific}

        <div class="card-section-label">Material</div>
        <div class="prop-row">
            <label>Type</label>
            <select class="card-input mat-input" data-mat="type">
                <option value="lambertian" ${matType==="lambertian"?"selected":""}>Lambertian</option>
                <option value="metal"      ${matType==="metal"?"selected":""}>Metal</option>
                <option value="dielectric" ${matType==="dielectric"?"selected":""}>Dielectric</option>
                <option value="emissive"   ${matType==="emissive"?"selected":""}>Emissive</option>
            </select>
        </div>
        <div class="mat-params">
            ${buildMatParamsHTML(matType, matColor, mat)}
        </div>
    `;
}

function buildMatParamsHTML(matType, matColor, mat) {
    if (matType === "lambertian") {
        return `<div class="prop-row"><label>Color</label><input class="card-input mat-input" data-mat="color" type="color" value="${matColor}"></div>`;
    } else if (matType === "metal") {
        return `<div class="prop-row"><label>Color</label><input class="card-input mat-input" data-mat="color" type="color" value="${matColor}"></div>
                <div class="prop-row"><label>Fuzz</label><input class="card-input mat-input" data-mat="fuzz" type="number" value="${(mat&&mat.fuzz)||0}" step="0.05" min="0" max="1"></div>`;
    } else if (matType === "dielectric") {
        return `<div class="prop-row"><label>IOR</label><input class="card-input mat-input" data-mat="refIdx" type="number" value="${(mat&&mat.refIdx)||1.5}" step="0.1" min="1"></div>`;
    } else if (matType === "emissive") {
        return `<div class="prop-row"><label>Color</label><input class="card-input mat-input" data-mat="color" type="color" value="${matColor}"></div>
                <div class="prop-row"><label>Intensity</label><input class="card-input mat-input" data-mat="intensity" type="number" value="${(mat&&mat.intensity)||5}" step="0.5" min="0"></div>`;
    }
    return "";
}

function wireCardInputs(card, def) {
    function getDef() { return sceneObjects.find(o => o.id === def.id); }

    card.querySelectorAll(".card-input").forEach(input => {
        input.addEventListener("change", () => {
            const d = getDef();
            if (!d) return;
            pushUndo();
            applyInputToDef(input, d);

            if (input.dataset.mat === "type") {
                const matParamsDiv = card.querySelector(".mat-params");
                const matColor = rgbToHex(d.material.color || [0.5, 0.5, 0.5]);
                matParamsDiv.innerHTML = buildMatParamsHTML(d.material.type, matColor, d.material);
                matParamsDiv.querySelectorAll(".card-input").forEach(inp => {
                    inp.addEventListener("change", () => {
                        const dd = getDef();
                        if (!dd) return;
                        pushUndo();
                        applyInputToDef(inp, dd);
                        syncObject(dd);
                    });
                });
            }

            syncObject(d);
        });
    });
}

function applyInputToDef(input, def) {
    const field = input.dataset.field;
    const mat   = input.dataset.mat;

    if (field) {
        if (field === "smoothShading") {
            def.smoothShading = input.checked;
            return;
        }
        const val = parseFloat(input.value);
        switch (field) {
            case "pos0": def.position[0] = val; break;
            case "pos1": def.position[1] = val; break;
            case "pos2": def.position[2] = val; break;
            case "rot0": def.rotation[0] = val; break;
            case "rot1": def.rotation[1] = val; break;
            case "rot2": def.rotation[2] = val; break;
            case "scale0": if (!Array.isArray(def.scale)) def.scale=[1,1,1]; def.scale[0] = val; break;
            case "scale1": if (!Array.isArray(def.scale)) def.scale=[1,1,1]; def.scale[1] = val; break;
            case "scale2": if (!Array.isArray(def.scale)) def.scale=[1,1,1]; def.scale[2] = val; break;
            case "radius": def.radius     = val; break;
            case "size0":  def.size[0]    = val; break;
            case "size1":  def.size[1]    = val; break;
            case "size2":  def.size[2]    = val; break;
            case "v0x": def.vertices[0][0] = val; break;
            case "v0y": def.vertices[0][1] = val; break;
            case "v0z": def.vertices[0][2] = val; break;
            case "v1x": def.vertices[1][0] = val; break;
            case "v1y": def.vertices[1][1] = val; break;
            case "v1z": def.vertices[1][2] = val; break;
            case "v2x": def.vertices[2][0] = val; break;
            case "v2y": def.vertices[2][1] = val; break;
            case "v2z": def.vertices[2][2] = val; break;
        }
    } else if (mat) {
        if (!def.material) def.material = {};
        switch (mat) {
            case "type":      def.material.type      = input.value; break;
            case "color":     def.material.color     = hexToRgb(input.value); break;
            case "fuzz":      def.material.fuzz      = parseFloat(input.value); break;
            case "refIdx":    def.material.refIdx    = parseFloat(input.value); break;
            case "intensity": def.material.intensity = parseFloat(input.value); break;
        }
    }
}

async function syncObject(def) {
    rebuildMeshForDef(def);
    try {
        await window.go.main.App.UpdateObject(def);
    } catch (e) {
        console.error("UpdateObject failed:", e);
    }
}

function toggleCard(card) {
    const isExpanded = card.classList.toggle("expanded");
    card.querySelector(".obj-toggle").textContent = isExpanded ? "▼" : "▶";
}

async function removeObject(id) {
    try {
        pushUndo();
        await window.go.main.App.RemoveObject(id);
        sceneObjects = sceneObjects.filter(o => o.id !== id);
        removeMeshById(id);
        const card = document.querySelector(`.obj-card[data-id="${id}"]`);
        if (card) card.remove();
    } catch (e) {
        console.error("RemoveObject failed:", e);
    }
}

async function duplicateObject(id) {
    const src = sceneObjects.find(o => o.id === id);
    if (!src) return;
    try {
        pushUndo();
        const newDef = await window.go.main.App.DuplicateObject(src);
        sceneObjects.push(newDef);
        appendObjectCard(newDef);
        addMeshForDef(newDef);
        selectObject(newDef.id);
    } catch (e) {
        console.error("DuplicateObject failed:", e);
    }
}

function applyCanvasZoom() {
    canvas.style.width  = Math.round(canvas.width  * zoomScale) + "px";
    canvas.style.height = Math.round(canvas.height * zoomScale) + "px";
}

// ─── Render ───────────────────────────────────────────────────────────────────

async function toggleRender() {
    if (rendering) {
        const btn = document.getElementById("render-btn");
        btn.disabled = true;
        btn.textContent = "Stopping...";
        await window.go.main.App.StopRender();
    } else {
        startRender();
    }
}

async function togglePause() {
    const btn = document.getElementById("pause-btn");
    if (paused) {
        await window.go.main.App.ResumeRender();
        paused = false;
        btn.textContent = "Pause";
    } else {
        await window.go.main.App.PauseRender();
        paused = true;
        btn.textContent = "Resume";
    }
}

async function startRender() {
    const config = {
        width:           parseInt(document.getElementById("width-input").value)  || 400,
        height:          parseInt(document.getElementById("height-input").value) || 400,
        samplesPerPixel: parseInt(document.getElementById("spp-input").value)    || 100,
        maxDepth:        parseInt(document.getElementById("depth-input").value)  || 30,
        tileSize:        parseInt(document.getElementById("tile-input").value)   || 16,
        camera: {
            from: [
                parseFloat(document.getElementById("cam-from-x").value) || 0,
                parseFloat(document.getElementById("cam-from-y").value) || 0,
                parseFloat(document.getElementById("cam-from-z").value) || 0,
            ],
            at: [
                parseFloat(document.getElementById("cam-at-x").value) || 0,
                parseFloat(document.getElementById("cam-at-y").value) || 0,
                parseFloat(document.getElementById("cam-at-z").value) || 0,
            ],
            fov: parseFloat(document.getElementById("cam-fov").value) || 55,
        },
    };

    canvas.width  = config.width;
    canvas.height = config.height;
    zoomScale = 1;
    canvas.style.width  = "";
    canvas.style.height = "";
    ctx.fillStyle = "#000";
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    const btn = document.getElementById("render-btn");
    btn.textContent = "Stop Render";
    btn.disabled    = false;
    rendering = true;
    paused    = false;

    const pauseBtn = document.getElementById("pause-btn");
    pauseBtn.textContent    = "Pause";
    pauseBtn.style.display  = "inline-block";

    tilesCompleted = 0;
    updateProgress(0, 0);
    document.getElementById("denoise-controls").style.display = "none";

    const info = await window.go.main.App.StartRender(config);
    if (info.error) {
        document.getElementById("progress-text").textContent = "Error: " + info.error;
        rendering = false;
        btn.textContent = "Start Render";
        pauseBtn.style.display = "none";
        return;
    }
    totalTiles = info.totalTiles;
    updateProgress(0, totalTiles);
}

function onTileComplete(evt) {
    const binaryString = atob(evt.rgba);
    const len   = binaryString.length;
    const bytes = new Uint8ClampedArray(len);
    for (let i = 0; i < len; i++) bytes[i] = binaryString.charCodeAt(i);
    ctx.putImageData(new ImageData(bytes, evt.width, evt.height), evt.x0, evt.y0);
    tilesCompleted++;
    updateProgress(tilesCompleted, totalTiles);
}

function onRenderComplete() {
    const btn = document.getElementById("render-btn");
    btn.disabled = false;
    rendering = false;
    paused    = false;

    const pauseBtn = document.getElementById("pause-btn");
    pauseBtn.style.display = "none";
    pauseBtn.textContent   = "Pause";

    if (!document.getElementById("progress-text").textContent.includes("Error")) {
        if (tilesCompleted < totalTiles && totalTiles > 0) {
            btn.textContent = "Start Render";
            document.getElementById("progress-text").textContent =
                "Stopped (" + tilesCompleted + " / " + totalTiles + " tiles)";
        } else {
            btn.textContent = "Start Render";
            document.getElementById("progress-text").textContent = "Complete!";
            document.getElementById("denoise-controls").style.display = "block";
        }
    } else {
        btn.textContent = "Start Render";
    }
}

function onRenderError(msg) {
    console.error("Render error:", msg);
    document.getElementById("progress-text").textContent = "Error: " + msg;
}

function updateProgress(done, total) {
    const bar  = document.getElementById("progress-bar");
    const text = document.getElementById("progress-text");
    if (total === 0) { bar.style.width = "0%"; text.textContent = "Starting..."; return; }
    const pct = (done / total * 100).toFixed(1);
    bar.style.width  = pct + "%";
    text.textContent = done + " / " + total + " (" + pct + "%)";
}

async function applyDenoise() {
    const method = document.getElementById("denoise-method").value;
    const btn    = document.getElementById("denoise-btn");
    btn.disabled    = true;
    btn.textContent = "Denoising...";
    const ok = await window.go.main.App.ApplyDenoise(method);
    btn.disabled    = false;
    btn.textContent = "Denoise";
    if (!ok) {
        document.getElementById("progress-text").textContent = "Denoise failed (no image)";
    } else {
        document.getElementById("progress-text").textContent = "Denoised!";
    }
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

function rgbToHex(rgb) {
    if (!rgb || rgb.length < 3) return "#808080";
    const r = Math.round(Math.min(1, rgb[0]) * 255);
    const g = Math.round(Math.min(1, rgb[1]) * 255);
    const b = Math.round(Math.min(1, rgb[2]) * 255);
    return "#" + ((1 << 24) | (r << 16) | (g << 8) | b).toString(16).slice(1);
}

function hexToRgb(hex) {
    const n = parseInt(hex.slice(1), 16);
    return [((n >> 16) & 0xff) / 255, ((n >> 8) & 0xff) / 255, (n & 0xff) / 255];
}

function escHtml(s) {
    return String(s)
        .replace(/&/g, "&amp;").replace(/</g, "&lt;")
        .replace(/>/g, "&gt;").replace(/"/g, "&quot;");
}

// ─── Global exports for onclick= attributes ───────────────────────────────────

window.toggleRender     = toggleRender;
window.togglePause      = togglePause;
window.applyDenoise     = applyDenoise;
window.setEnvironment   = setEnvironment;
window.togglePresetMenu = togglePresetMenu;
window.loadPreset       = loadPreset;
window.toggleAddMenu    = toggleAddMenu;
window.addBuiltinObject = addBuiltinObject;
window.loadObjFile      = loadObjFile;
