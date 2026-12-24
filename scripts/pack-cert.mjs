#!/usr/bin/env node
/**
 * Công cụ mã hóa kho chứng chỉ SSL (.crt + .key -> certs/certs.vault)
 * Chuẩn mã hóa: scrypt (N=32768, r=8, p=1) + AES-256-GCM (tương thích 100% với `v2bx cert unlock`)
 *
 * Cách dùng trên Windows / Linux / macOS (không cần cài Go):
 *   node scripts/pack-cert.mjs
 */

import crypto from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import readline from "node:readline";
import { fileURLToPath } from "node:url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const projectRoot = path.resolve(__dirname, "..");

const certDir = path.join(projectRoot, "certs");
const outputPath = path.join(certDir, "certs.vault");

const SCRYPT_N = 32768;
const SCRYPT_R = 8;
const SCRYPT_P = 1;
const KEY_LEN = 32;
const SALT_LEN = 16;
const NONCE_LEN = 12;

function ask(rl, question) {
  return new Promise((resolve) => rl.question(question, (ans) => resolve(ans.trim())));
}

function loadCertPairs(dir) {
  if (!fs.existsSync(dir)) {
    return [];
  }
  const files = fs.readdirSync(dir).sort();
  const entries = [];
  for (const file of files) {
    if (!file.endsWith(".crt")) continue;
    const name = file.slice(0, -4);
    const certPath = path.join(dir, file);
    const keyPath = path.join(dir, `${name}.key`);
    if (!fs.existsSync(keyPath)) {
      console.warn(`[CẢNH BÁO] Bỏ qua ${file} vì thiếu tệp khóa riêng ${name}.key`);
      continue;
    }

    const certPem = fs.readFileSync(certPath, "utf8");
    const keyPem = fs.readFileSync(keyPath, "utf8");

    // Xác thực cặp chứng chỉ + khóa riêng khớp nhau trước khi mã hóa
    const x509 = new crypto.X509Certificate(certPem);
    const privKey = crypto.createPrivateKey(keyPem);
    const pubFromKey = crypto.createPublicKey(privKey).export({ type: "spki", format: "pem" });
    const pubFromCert = x509.publicKey.export({ type: "spki", format: "pem" });
    if (pubFromKey !== pubFromCert) {
      throw new Error(`Chứng chỉ ${file} và khóa ${name}.key KHÔNG khớp nhau!`);
    }

    entries.push({
      name,
      cert_pem: certPem.replace(/\r\n/g, "\n"),
      key_pem: keyPem.replace(/\r\n/g, "\n"),
      validTo: x509.validTo,
    });
  }
  return entries;
}

export function encryptVault(certs, password) {
  const payload = JSON.stringify({
    certs: certs.map(({ name, cert_pem, key_pem }) => ({ name, cert_pem, key_pem })),
  });
  const salt = crypto.randomBytes(SALT_LEN);
  const nonce = crypto.randomBytes(NONCE_LEN);
  const key = crypto.scryptSync(Buffer.from(password, "utf8"), salt, KEY_LEN, {
    N: SCRYPT_N,
    r: SCRYPT_R,
    p: SCRYPT_P,
    maxmem: 64 * 1024 * 1024,
  });

  const cipher = crypto.createCipheriv("aes-256-gcm", key, nonce);
  const enc = Buffer.concat([cipher.update(Buffer.from(payload, "utf8")), cipher.final()]);
  const tag = cipher.getAuthTag();
  const ciphertext = Buffer.concat([enc, tag]);

  return JSON.stringify(
    {
      version: 1,
      kdf: "scrypt",
      n: SCRYPT_N,
      r: SCRYPT_R,
      p: SCRYPT_P,
      salt: salt.toString("base64"),
      nonce: nonce.toString("base64"),
      ciphertext: ciphertext.toString("base64"),
    },
    null,
    2
  ) + "\n";
}

export function decryptVault(vaultJson, password) {
  const vf = JSON.parse(vaultJson);
  const salt = Buffer.from(vf.salt, "base64");
  const nonce = Buffer.from(vf.nonce, "base64");
  const combined = Buffer.from(vf.ciphertext, "base64");
  const enc = combined.subarray(0, combined.length - 16);
  const tag = combined.subarray(combined.length - 16);

  const key = crypto.scryptSync(Buffer.from(password, "utf8"), salt, KEY_LEN, {
    N: vf.n,
    r: vf.r,
    p: vf.p,
    maxmem: 64 * 1024 * 1024,
  });

  const decipher = crypto.createDecipheriv("aes-256-gcm", key, nonce);
  decipher.setAuthTag(tag);
  const plain = Buffer.concat([decipher.update(enc), decipher.final()]).toString("utf8");
  return JSON.parse(plain);
}

async function main() {
  console.log("====================================================");
  console.log("   MÃ HÓA KHO CHỨNG CHỈ SSL (V2bX certs.vault)      ");
  console.log("====================================================");

  const certs = loadCertPairs(certDir);
  if (certs.length === 0) {
    console.error(`[LỖI] Không tìm thấy cặp .crt + .key nào trong thư mục: ${certDir}`);
    process.exit(1);
  }

  console.log(`Tìm thấy ${certs.length} chứng chỉ hợp lệ trong certs/:`);
  for (const c of certs) {
    console.log(`  - ${c.name} (hạn đến: ${c.validTo})`);
  }
  console.log("");

  let password = process.env.V2BX_VAULT_PASSWORD || "";
  if (!password) {
    const rl = readline.createInterface({ input: process.stdin, output: process.stdout });
    password = await ask(rl, "Nhập mật khẩu bảo vệ kho chứng chỉ (khuyên dùng >= 8 ký tự): ");
    if (password.length < 4) {
      rl.close();
      console.error("[LỖI] Mật khẩu quá ngắn (cần ít nhất 4 ký tự).");
      process.exit(1);
    }
    const confirm = await ask(rl, "Nhập lại mật khẩu để xác nhận: ");
    rl.close();
    if (password !== confirm) {
      console.error("[LỖI] Hai lần nhập mật khẩu không khớp!");
      process.exit(1);
    }
  }

  console.log("\nĐang mã hóa bằng scrypt + AES-256-GCM...");
  const vaultText = encryptVault(certs, password);

  // Tự kiểm tra giải mã ngược lại để chắc chắn 100% không lỗi
  const verify = decryptVault(vaultText, password);
  if (!verify.certs || verify.certs.length !== certs.length) {
    throw new Error("Tự kiểm tra giải mã thất bại!");
  }

  fs.writeFileSync(outputPath, vaultText, "utf8");
  console.log(`\n[THÀNH CÔNG] Đã tạo tệp kho mã hóa tại: ${outputPath}`);
  console.log("Bạn có thể đẩy code lên GitHub Public thoải mái:");
  console.log("  - Tệp certs/certs.vault (ĐÃ MÃ HÓA) sẽ được đẩy lên và đóng gói sẵn vào Release.");
  console.log("  - Các tệp .crt / .key gốc đã được .gitignore chặn lại, KHÔNG bị lộ lên GitHub.");
  console.log("  - Trên VPS Ubuntu, chỉ cần chạy: v2bx cert unlock -> nhập mật khẩu là xong!");
}

const isDirectRun = process.argv[1] && path.resolve(process.argv[1]) === __filename;
if (isDirectRun) {
  main().catch((err) => {
    console.error("[LỖI]", err.message || err);
    process.exit(1);
  });
}
