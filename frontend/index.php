<?php
$apiUrlBase = "http://localhost:8080/api/queues";
$response = @file_get_contents($apiUrlBase);
$queues = $response ? json_decode($response, true) : [];
?>

<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <title>Sistem Antrian Service Mobil - Konsumen</title>
    <style>
        body { font-family: Arial, sans-serif; background-color: #0f172a; color: #f8fafc; padding: 40px; }
        .container { max-width: 950px; margin: 0 auto; }
        .form-box { background: #1e293b; padding: 25px; border-radius: 8px; margin-bottom: 30px; border-left: 4px solid #3b82f6; }
        input, textarea, button { width: 100%; padding: 12px; margin-top: 8px; border-radius: 6px; border: 1px solid #475569; box-sizing: border-box; }
        input, textarea { background-color: #0f172a; color: #fff; }
        button { background-color: #2563eb; color: white; font-weight: bold; cursor: pointer; border: none; }
        button:hover { background-color: #1d4ed8; }
        table { width: 100%; border-collapse: collapse; background-color: #1e293b; border-radius: 8px; overflow: hidden; }
        th, td { padding: 14px; text-align: left; border-bottom: 1px solid #334155; }
        th { background-color: #2563eb; color: white; }
        .badge { padding: 6px 10px; border-radius: 4px; font-weight: bold; font-size: 11px; display: inline-block; }
        .badge-antri { background-color: #ef4444; color: #fff; }
        .badge-kerja { background-color: #f59e0b; color: #000; }
        .badge-selesai { background-color: #10b981; color: #fff; }
        #secretAdminTrigger { cursor: default; user-select: none; }

        .modal-overlay {
            display: none; 
            position: fixed; 
            z-index: 9999; 
            left: 0; 
            top: 0; 
            width: 100%; 
            height: 100%; 
            background-color: rgba(15, 23, 42, 0.85); /* Berbasis warna slate-900 */
            backdrop-filter: blur(5px);
        }
        .modal-box {
            background-color: #1e293b; 
            margin: 15% auto; 
            padding: 30px; 
            border-radius: 16px; 
            width: 85%; 
            max-width: 380px; 
            text-align: center; 
            border: 1px solid #334155; 
            box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.3), 0 10px 10px -5px rgba(0, 0, 0, 0.2);
        }
        .modal-box h3 { color: #10b981; margin: 0 0 8px 0; font-size: 20px; font-weight: 600; }
        .modal-box p { font-size: 14px; color: #94a3b8; margin: 0; }
        .queue-number-display { 
            font-size: 80px; 
            font-weight: 800; 
            color: #3b82f6; 
            margin: 15px 0; 
            font-family: 'Courier New', Courier, monospace;
            letter-spacing: 4px;
        }
    </style>
</head>
<body>

<div class="container">
    <h2><span id="secretAdminTrigger">🚗</span> Pendaftaran & Monitoring Antrean Bengkel</h2>

    <div class="form-box">
        <h3>Pendaftaran Antrean Mandiri</h3>
        <form id="formQueue">
            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 15px;">
                <div>
                    <label>Model / Tipe Mobil:</label>
                    <input type="text" id="carModel" required placeholder="Toyota Avanza">
                </div>
                <div>
                    <label>Nomor Polisi (Plat No):</label>
                    <input type="text" id="licensePlate" required placeholder="B 1234 ABC" style="text-transform: uppercase;">
                </div>
            </div>
            <label style="margin-top: 15px; display:block;">Jenis Service / Keluhan:</label>
            <textarea id="serviceType" rows="2" required placeholder="Jelaskan kendala atau keluhan mobil Anda..."></textarea>
            <button type="submit" style="margin-top: 15px;">Daftarkan</button>
        </form>
    </div>

    <h3>Live Progress Monitor</h3>
    <table>
        <thead>
            <tr>
                <th>NO_ANTRIAN</th>
                <th>MOBIL</th>
                <th>PLAT NOMOR</th>
                <th>JENIS SERVICE</th>
                <th>ESTIMASI BIAYA</th>
                <th>STATUS</th>
            </tr>
        </thead>
        <tbody>
            <?php 
            $hasActiveQueue = false;
            if (!empty($queues)): 
                foreach ($queues as $q): 
                    if ($q['status'] === 'KELUAR') continue;
                    $hasActiveQueue = true;
            ?>
                    <tr>
                        <td><strong><?php echo str_pad($q['id'], 3, '0', STR_PAD_LEFT); ?></strong></td>
                        <td><strong><?php echo htmlspecialchars($q['car_model']); ?></strong></td>
                        <td><span style="font-family: monospace; font-size: 14px;"><?php echo htmlspecialchars($q['license_plate']); ?></span></td>
                        <td><?php echo htmlspecialchars($q['service_type']); ?></td>
                        <td>
                            <span style="color: #10b981; font-weight: bold;">
                                <?php echo ($q['price'] > 0) ? 'Rp ' . number_format($q['price'], 0, ',', '.') : '-'; ?>
                            </span>
                        </td>
                        <td>
                            <?php if ($q['status'] === 'ANTRI'): ?>
                                <span class="badge badge-antri">ANTRI</span>
                            <?php elseif ($q['status'] === 'DIKERJAKAN'): ?>
                                <span class="badge badge-kerja">DIKERJAKAN</span>
                            <?php else: ?>
                                <span class="badge badge-selesai">SELESAI</span>
                            <?php endif; ?>
                        </td>
                    </tr>
                <?php endforeach; ?>
            <?php endif; ?>
            
            <?php if (!$hasActiveQueue): ?>
                <tr><td colspan="6" style="text-align: center;">Belum ada antrian service aktif saat ini.</td></tr>
            <?php endif; ?>
        </tbody>
    </table>
</div>

<div id="successModal" class="modal-overlay">
    <div class="modal-box">
        <h3>Pendaftaran Berhasil</h3>
        <p>Nomor Antrian Anda</p>
        <div id="queueNumDisplay" class="queue-number-display">000</div>
        <p>Silakan serahkan kunci ke mekanik</p>
    </div>
</div>

<script>
let clickCount = 0;
document.getElementById('secretAdminTrigger').addEventListener('click', function() {
    clickCount++;
    if (clickCount === 5) {
        window.location.href = 'admin.php';
    }
    setTimeout(() => { clickCount = 0; }, 2000);
});

document.getElementById('formQueue').addEventListener('submit', async function(e) {
    e.preventDefault();
    const car_model = document.getElementById('carModel').value;
    const license_plate = document.getElementById('licensePlate').value.toUpperCase();
    const service_type = document.getElementById('serviceType').value;

    try {
        const response = await fetch("http://localhost:8080/api/queues", {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ car_model, license_plate, service_type })
        });
        
        if (response.ok) {
            const result = await response.json();
            const formattedId = String(result.id).padStart(3, '0');
            document.getElementById('queueNumDisplay').innerText = formattedId;
            const modal = document.getElementById('successModal');
            modal.style.display = 'block';

            setTimeout(() => {
                window.addEventListener('click', function closePopup() {
                    modal.style.display = 'none';
                    window.removeEventListener('click', closePopup);
                    location.reload(); 
                });
            }, 100);
        }
    } catch (error) { console.error(error); }
});
</script>
</body>
</html>