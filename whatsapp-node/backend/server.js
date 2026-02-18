const express = require("express");
const path = require("path");
const grpc = require("@grpc/grpc-js");
const protoLoader = require("@grpc/proto-loader");

const app = express();
app.use(express.json());
app.use(express.static(path.resolve(__dirname, "../frontend")));

const PROTO_PATH = path.resolve(__dirname, "proto/whatsapp.proto");

const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
    keepCase: true,
    longs: String,
    enums: String,
    defaults: true,
    oneofs: true,
});

const proto = grpc.loadPackageDefinition(packageDefinition).proto;

const GRPC_HOST = process.env.GRPC_HOST || "localhost:9000";

const grpcClient = new proto.WhatsAppService(
    GRPC_HOST,
    grpc.credentials.createInsecure()
);

app.post("/api/v1/getSettings", (req, res) => {
    const { idInstance, apiTokenInstance } = req.body;

    grpcClient.GetSettings({ idInstance, apiTokenInstance }, (err, response) => {
        if (err) {
            console.error("gRPC error:", err);
            return res.status(500).json({ error: err.message });
        }
        res.json(response);
    });
});

app.post("/api/v1/getStateInstance", (req, res) => {
    const { idInstance, apiTokenInstance } = req.body;

    grpcClient.GetStateInstance({ idInstance, apiTokenInstance }, (err, response) => {
        if (err) return res.status(500).json({ error: err.message });
        res.json(response);
    });
});

app.post("/api/v1/sendMessage", (req, res) => {
    grpcClient.SendMessage(req.body, (err, response) => {
        if (err) return res.status(500).json({ error: err.message });
        res.json(response);
    });
});

app.post("/api/v1/sendFileByUrl", (req, res) => {
    grpcClient.SendFileByUrl(req.body, (err, response) => {
        if (err) return res.status(500).json({ error: err.message });
        res.json(response);
    });
});

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
    console.log(`HTTP сервер запущен на порту ${PORT}`);
    console.log(`Go gRPC сервер должен быть на ${GRPC_HOST}`);
});