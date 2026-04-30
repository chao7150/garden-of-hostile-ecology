import React, { useEffect, useRef } from 'react';
import * as THREE from 'three';
import { AttackEvent, GridData } from "../../../shared/types";
import { GRID_CELL_COUNT, GRID_SIZE, ipToIndex } from "../../../shared/ipMapping";

interface GardenCanvasProps {
  lastEvent: AttackEvent | null;
  grid: GridData;
}

const FADE_DURATION = 20; // 秒単位。20秒で消える

const GardenCanvas: React.FC<GardenCanvasProps> = ({ lastEvent }) => {
  const containerRef = useRef<HTMLDivElement>(null);
  // 輝度の配列。attack_event で直接 1.0 をセット、毎フレーム減衰
  const intensitiesRef = useRef<Float32Array>(new Float32Array(GRID_CELL_COUNT).fill(0));

  useEffect(() => {
    if (!containerRef.current) return;
    const container = containerRef.current;

    // ---- Three.js セットアップ ----
    const scene = new THREE.Scene();
    scene.background = new THREE.Color(0x050505);

    const camera = new THREE.PerspectiveCamera(60, container.clientWidth / container.clientHeight, 0.1, 1000);
    camera.position.z = 25;

    const renderer = new THREE.WebGLRenderer({ antialias: true });
    renderer.setPixelRatio(window.devicePixelRatio);
    renderer.setSize(container.clientWidth, container.clientHeight);
    container.appendChild(renderer.domElement);

    // ---- 20×20 グリッド ----
    const geometry = new THREE.PlaneGeometry(0.85, 0.85);
    const material = new THREE.MeshBasicMaterial({ color: 0xffffff });
    const mesh = new THREE.InstancedMesh(geometry, material, GRID_CELL_COUNT);

    const dummy = new THREE.Object3D();
    const col = new THREE.Color();

    for (let i = 0; i < GRID_CELL_COUNT; i++) {
      dummy.position.set(
        (i % GRID_SIZE) - (GRID_SIZE - 1) / 2,
        (GRID_SIZE - 1) / 2 - Math.floor(i / GRID_SIZE),
        0,
      );
      dummy.updateMatrix();
      mesh.setMatrixAt(i, dummy.matrix);
      mesh.setColorAt(i, col.setRGB(0.05, 0.05, 0.05)); // ダーク背景
    }
    mesh.instanceMatrix.needsUpdate = true;
    if (mesh.instanceColor) mesh.instanceColor.needsUpdate = true;
    scene.add(mesh);

    // 診断: 起動直後にセル 200 を光らせて描画パイプラインを確認
  const diagnosticIndex = Math.floor(GRID_CELL_COUNT / 2);
  intensitiesRef.current[diagnosticIndex] = 1.0;
  console.log('[GardenCanvas] init: set diagnostic cell to 1.0 for pipeline check');

    // ---- アニメーションループ ----
    let lastTime = performance.now();
    let animId: number;
  const next = new Float32Array(GRID_CELL_COUNT);

    const animate = () => {
      animId = requestAnimationFrame(animate);
      const now = performance.now();
      const dt = Math.min((now - lastTime) / 1000, 0.05);
      lastTime = now;

      const cur = intensitiesRef.current;

      // 1. 単純減衰 + 軽い拡散
      for (let i = 0; i < GRID_CELL_COUNT; i++) {
        const x = i % GRID_SIZE;
        const y = Math.floor(i / GRID_SIZE);
        let nbSum = 0, nbCount = 0;
        if (x > 0)  { nbSum += cur[i - 1]; nbCount++; }
        if (x < GRID_SIZE - 1) { nbSum += cur[i + 1]; nbCount++; }
        if (y > 0)  { nbSum += cur[i - GRID_SIZE]; nbCount++; }
        if (y < GRID_SIZE - 1) { nbSum += cur[i + GRID_SIZE]; nbCount++; }
        const avg = nbCount > 0 ? nbSum / nbCount : 0;

        // 周囲との差分で拡散 (熱方程式)
        const diffusion = (avg - cur[i]) * 0.3 * dt;
        // 絶対減衰: 1/FADE_DURATION 秒ごとに 1 減る
        const decay = cur[i] * (1 / FADE_DURATION) * dt;

        next[i] = Math.max(0, cur[i] + diffusion - decay);
      }
      cur.set(next);

      // 2. 描画
      for (let i = 0; i < GRID_CELL_COUNT; i++) {
        const v = cur[i];
        if (v > 0.005) {
          col.setRGB(0, Math.min(1, v), 0);
        } else {
          col.setRGB(0.05, 0.05, 0.05);
        }
        mesh.setColorAt(i, col);
      }
      if (mesh.instanceColor) mesh.instanceColor.needsUpdate = true;
      renderer.render(scene, camera);
    };

    animate();

    const onResize = () => {
      camera.aspect = container.clientWidth / container.clientHeight;
      camera.updateProjectionMatrix();
      renderer.setSize(container.clientWidth, container.clientHeight);
    };
    window.addEventListener('resize', onResize);

    return () => {
      cancelAnimationFrame(animId);
      window.removeEventListener('resize', onResize);
      renderer.dispose();
      if (container.contains(renderer.domElement)) {
        container.removeChild(renderer.domElement);
      }
    };
  }, []);

  useEffect(() => {
    if (lastEvent) {
      const index = ipToIndex(lastEvent.source_ip);
      console.log(`[GardenCanvas] attack index=${index} ip=${lastEvent.source_ip}`);
      intensitiesRef.current[index] = 1.0;
    }
  }, [lastEvent]);

  return (
    <div
      ref={containerRef}
      style={{ width: '100%', height: '100%', display: 'block' }}
    />
  );
};

export default GardenCanvas;
