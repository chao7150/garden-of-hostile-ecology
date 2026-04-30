import React, { useEffect, useState, useRef } from "react";
import { io, Socket } from "socket.io-client";
import GardenCanvas from "./components/GardenCanvas";
import { AttackEvent, GridData } from "../../shared/types";
import { GRID_CELL_COUNT } from "../../shared/ipMapping";

function App() {
  const [lastEvent, setLastEvent] = useState<AttackEvent | null>(null);
  const [grid, setGrid] = useState<GridData>(new Array(GRID_CELL_COUNT).fill(0));
  const socketRef = useRef<Socket | null>(null);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const dateParam = params.get("date");

    socketRef.current = io("http://localhost:3001", {
      query: dateParam ? { date: dateParam } : {},
    });

    socketRef.current.on("attack_event", (event: AttackEvent) => {
      console.log("Received event:", event);
      // 同じ中身のイベントだと React が「変更なし」と判断して再レンダリングをスキップする場合があるため、
      // 常に新しいオブジェクトとしてセットし、タイムスタンプを強制更新する
      setLastEvent({ ...event, _received_at: Date.now() } as any);
    });

    socketRef.current.on("grid_update", (newGrid: number[]) => {
      console.log(
        "Received grid update, non-zero counts:",
        newGrid.filter((v) => v > 0).length,
      );
      setGrid([...newGrid]); // 新しい配列としてセットして再レンダリングを確実にする
    });

    return () => {
      socketRef.current?.disconnect();
    };
  }, []);

  return (
    <div
      style={{
        width: "100vw",
        height: "100vh",
        backgroundColor: "#050505",
        margin: 0,
        overflow: "hidden",
        position: "relative",
      }}
    >
      <GardenCanvas lastEvent={lastEvent} grid={grid} />

      {/* UI Overlay */}
      <div
        style={{
          position: "absolute",
          top: 20,
          left: 20,
          color: "#00ff00",
          fontFamily: "monospace",
          pointerEvents: "none",
        }}
      >
        <h1>HOSTILE ECOLOGY: THE GARDEN</h1>
        {lastEvent && (
          <div
            style={{
              backgroundColor: "rgba(0, 40, 0, 0.7)",
              padding: "10px",
              borderRadius: "4px",
              borderLeft: "3px solid #00ff00",
            }}
          >
            <div>LAST ATTACK DETECTED</div>
            <div>SOURCE: {lastEvent.source_ip}</div>
            <div>PROTO: {lastEvent.protocol}</div>
            <div>PAYLOAD: {lastEvent.payload_size} bytes</div>
          </div>
        )}
      </div>
    </div>
  );
}

export default App;
