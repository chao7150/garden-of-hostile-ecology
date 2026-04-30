import Fastify from "fastify";
import socketio from "fastify-socket.io";
import cors from "@fastify/cors";
import { Server } from "socket.io";
import { AttackEvent } from "../shared/types";
import { GRID_CELL_COUNT, ipToIndex } from "../shared/ipMapping";

declare module "fastify" {
  interface FastifyInstance {
    io: Server;
  }
}

const fastify = Fastify({ logger: true });

fastify.register(cors, {
  origin: "*",
  methods: ["GET", "POST"],
});

fastify.register(socketio, {
  cors: {
    origin: "*",
    methods: ["GET", "POST"],
  },
});

interface DummyEvent {
  ip: string;
  timestamp: number;
}

// ダミーの履歴データを保持
const dummyHistory: DummyEvent[] = [];

// サーバー起動時に直近30日のダミーデータを生成
function generateDummyHistory() {
  const now = Date.now();
  const thirtyDays = 30 * 24 * 60 * 60 * 1000;
  for (let i = 0; i < 5000; i++) {
    dummyHistory.push({
      ip: `${Math.floor(Math.random() * 256)}.${Math.floor(Math.random() * 256)}.${Math.floor(Math.random() * 256)}.${Math.floor(Math.random() * 256)}`,
      timestamp: now - Math.random() * thirtyDays,
    });
  }
  console.log(`Generated ${dummyHistory.length} dummy history events.`);
}

generateDummyHistory();

// 20x20のグリッドデータを生成する関数
async function getGridData(baseDate?: string) {
  const grid = new Array(GRID_CELL_COUNT).fill(0);

  // baseDateが指定されている場合はその日を基準に、そうでない場合は現在
  const targetTs = baseDate ? new Date(baseDate).getTime() : Date.now();
  const sevenDays = 7 * 24 * 60 * 60 * 1000;

  // 外部DBに依存せずダミーデータから計算
  const relevantEvents = dummyHistory.filter(
    (e) => e.timestamp <= targetTs && e.timestamp > targetTs - sevenDays,
  );

  for (const event of relevantEvents) {
    const index = ipToIndex(event.ip);
    if (index >= 0 && index < GRID_CELL_COUNT) {
      grid[index] += 1;
    }
  }

  console.log(
    `Computed grid from ${relevantEvents.length} events for reference: ${new Date(targetTs).toISOString()}`,
  );
  return grid;
}

fastify.ready((err) => {
  if (err) throw err;

  fastify.io.on("connection", async (socket) => {
    console.log(`Client connected: ${socket.id}`);

    // 接続時に最新のグリッドデータを送る
    // クライアントから日付指定がある場合はそれを使用する
    const baseDate = socket.handshake.query.date as string | undefined;
    console.log(
      `Sending initial grid update to client (baseDate: ${baseDate || "now"})`,
    );
    const grid = await getGridData(baseDate);
    socket.emit("grid_update", grid);

    socket.on("disconnect", () => {
      console.log(`Client disconnected: ${socket.id}`);
    });
  });

  // 10秒ごとにグリッドデータを更新して配信
  setInterval(async () => {
    console.log("Periodic fetching grid data...");
    const grid = await getGridData();
    console.log(
      `Broadcasting grid update (non-zero cells: ${grid.filter((v) => v > 0).length})`,
    );
    fastify.io.emit("grid_update", grid);
  }, 10000);

  // リアルタイムの攻撃イベントも引き続き配信（演出用）
  // 実際はRabbitMQ等から取得するはずだが、現状はダミー
  setInterval(() => {
    const dummyEvent: AttackEvent = {
      source_ip: `${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}`,
      protocol: Math.random() > 0.5 ? "SSH" : "HTTP",
      source_port: Math.floor(Math.random() * 65535),
      payload_size: Math.floor(Math.random() * 1024),
      timestamp: new Date().toISOString(),
    };
    console.log("Broadcasting dummy attack event:", dummyEvent.source_ip);
    fastify.io.emit("attack_event", dummyEvent);
  }, 5000);
});

const start = async () => {
  try {
    await fastify.listen({ port: 3001, host: "0.0.0.0" });
    console.log("Garden Orchestrator running on http://localhost:3001");
  } catch (err) {
    fastify.log.error(err);
    process.exit(1);
  }
};

start();
