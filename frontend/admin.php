<?php
$apiUrlBase = "http://localhost:8080/api/queues";
$response = @file_get_contents($apiUrlBase);
$queues = $response ? json_decode($response, true) : [];

$plateCounts = [];
if (!empty($queues)) {
    $plates = array_column($queues, 'license_plate');
    $plateCounts = array_count_values($plates);
}
?>

<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <title>Control Panel Bengkel - Admin</title>
    <style>
        body { font-family: Arial, sans-serif; background-color: #0f172a; color: #f8fafc; padding: 40px; }
        .container { max-width: 1200px; margin: 0 auto; }
        .header-area { display: flex; align-items: center; gap: 15px; margin-bottom: 25px; }
        .header-area h2 { margin: 0; font-size: 24px; }
        .btn-back { 
            background-color: #334155; 
            color: #f1f5f9; 
            padding: 10px 16px; 
            border-radius: 6px; 
            text-decoration: none; 
            font-size: 14px; 
            font-weight: bold; 
            border: 1px solid #475569;
            transition: background 0.2s;
        }
        .btn-back:hover { background-color: #475569; }
        .search-box { width: 100%; padding: 12px; font-size: 16px; border-radius: 6px; border: 1px solid #475569; background-color: #1e293b; color: #fff; margin-bottom: 25px; box-sizing: border-box; }
        table { width: 100%; border-collapse: collapse; background-color: #1e293b; border-radius: 8px; overflow: hidden; table-layout: fixed; }
        th, td { padding: 14px; text-align: left; border-bottom: 1px solid #334155; vertical-align: middle; }
        th { background-color: #dc2626; color: white; font-size: 13px; letter-spacing: 0.5px; }
        .col-id { width: 10%; }
        .col-model { width: 15%; }
        .col-plate { width: 15%; }
        .col-service { width: 25%; }
        .col-price { width: 13%; }
        .col-status { width: 10%; }
        .col-action { width: 22%; }
        .cell-service { word-wrap: break-word; white-space: normal; line-height: 1.4; color: #cbd5e1; }
        .badge { padding: 6px 10px; border-radius: 4px; font-weight: bold; font-size: 11px; display: inline-block; text-align: center; width: 80px; box-sizing: border-box; }
        .badge-antri { background-color: #ef4444; color: #fff; }
        .badge-kerja { background-color: #f59e0b; color: #000; }
        .badge-selesai { background-color: #10b981; color: #fff; }
        .badge-keluar { background-color: #64748b; color: #fff; }
        .btn-action { padding: 8px 12px; border-radius: 4px; text-decoration: none; color: #fff; font-size: 12px; margin-right: 4px; margin-bottom: 4px; display: inline-block; font-weight: bold; cursor: pointer; border: none; }
        .btn-next { background-color: #10b981; }
        .btn-next:hover { background-color: #059669; }
        .btn-archive { background-color: #64748b; }
        .btn-archive:hover { background-color: #475569; }
        .btn-edit { background-color: #3b82f6; }
        .btn-edit:hover { background-color: #2563eb; }
        .btn-delete { background-color: #ef4444; }
        .btn-delete:hover { background-color: #dc2626; }
        .modal { display: none; position: fixed; z-index: 100; left: 0; top: 0; width: 100%; height: 100%; background: rgba(0,0,0,0.6); }
        .modal-content { background: #1e293b; margin: 10% auto; padding: 25px; width: 400px; border-radius: 8px; border: 1px solid #475569; }
        .modal-content input, .modal-content textarea { width:100%; padding:10px; margin-top:5px; margin-bottom:15px; border-radius:4px; border:1px solid #475569; background:#0f172a; color:#fff; box-sizing: border-box;}
    </style>
</head>
<body>

<div class="container">
    <div class="header-area">
        <a href="index.php" class="btn-back">←</a>
        <h2>🛠️ Control Panel</h2>
    </div>

    <input type="text" id="searchPlate" class="search-box" onkeyup="filterTable()" placeholder="🔍   B 1234 ABC">

    <table id="tableQueues">
        <thead>
            <tr>
                <th class="col-id">NO_ANTRIAN</th>
                <th class="col-model">MOBIL</th>
                <th class="col-plate">PLAT NOMOR</th>
                <th class="col-service">JENIS SERVICE</th>
                <th class="col-price">TOTAL BIAYA</th>
                <th class="col-status">STATUS</th>
                <th class="col-action">AKSI KONTROL</th>
            </tr>
        </thead>
        <tbody>
            <?php if (!empty($queues)): ?>
                <?php foreach ($queues as $q): ?>
                    <tr id="row-<?php echo $q['id']; ?>">
                        <td><strong><?php echo str_pad($q['id'], 3, '0', STR_PAD_LEFT); ?></strong></td>
                        <td><strong><?php echo htmlspecialchars($q['car_model']); ?></strong></td>
                        <td class="cell-plate"><span style="font-family: monospace; font-size:14px; font-weight: bold;"><?php echo htmlspecialchars($q['license_plate']); ?></span></td>
                        <td class="cell-service"><?php echo htmlspecialchars($q['service_type']); ?></td>
                        <td>
                            <span style="color: #10b981; font-weight: bold;">
                                <?php echo $q['price'] > 0 ? 'Rp ' . number_format($q['price'], 0, ',', '.') : '-'; ?>
                            </span>
                            <?php 
                            $totalKunjungan = $plateCounts[$q['license_plate']] ?? 0;
                            if ($totalKunjungan > 0 && $totalKunjungan % 15 === 0 && $q['price'] > 0): 
                            ?>
                                <br><span style="color: #f59e0b; font-size: 10px; font-weight: bold;">(Diskon 10% Kelipatan 15x)</span>
                            <?php endif; ?>
                        </td>
                        <td>
                            <?php if ($q['status'] === 'ANTRI'): ?>
                                <span class="badge badge-antri">ANTRI</span>
                            <?php elseif ($q['status'] === 'DIKERJAKAN'): ?>
                                <span class="badge badge-kerja">KERJA</span>
                            <?php elseif ($q['status'] === 'SELESAI'): ?>
                                <span class="badge badge-selesai">SELESAI</span>
                            <?php else: ?>
                                <span class="badge badge-keluar">KELUAR</span>
                            <?php endif; ?>
                        </td>
                        <td>
                            <?php if ($q['status'] !== 'KELUAR'): ?>
                                <button class="btn-action <?php echo $q['status'] === 'SELESAI' ? 'btn-archive' : 'btn-next'; ?>" onclick="advanceStatus(<?php echo $q['id']; ?>, '<?php echo $q['status']; ?>')">
                                    <?php echo $q['status'] === 'ANTRI' ? 'Proses Kerja' : ($q['status'] === 'DIKERJAKAN' ? 'Set Selesai' : 'Arsipkan'); ?>
                                </button>
                            <?php else: ?>
                                <span style="color:#64748b; font-size:11px; font-weight:bold; margin-right:8px; display:inline-block; padding: 8px 0;">✓ Diarsipkan</span>
                            <?php endif; ?>
                            <button class="btn-action btn-edit" onclick="openEditModal(<?php echo $q['id']; ?>, '<?php echo htmlspecialchars($q['car_model']); ?>', '<?php echo htmlspecialchars($q['license_plate']); ?>', '<?php echo htmlspecialchars($q['service_type']); ?>', <?php echo $q['price']; ?>)">Edit</button>
                            <button class="btn-action btn-delete" onclick="deleteQueue(<?php echo $q['id']; ?>)">Hapus</button>
                        </td>
                    </tr>
                <?php endforeach; ?>
            <?php else: ?>
                <tr><td colspan="7" style="text-align: center;">Belum ada antrean kendaraan masuk.</td></tr>
            <?php endif; ?>
        </tbody>
    </table>
</div>

<div id="editModal" class="modal">
    <div class="modal-content">
        <h3>✏️ Edit Data Antrean Kendaraan</h3>
        <input type="hidden" id="editId">
        <label>Model Mobil:</label>
        <input type="text" id="editCarModel">
        <label>Plat Nomor:</label>
        <input type="text" id="editLicensePlate" style="text-transform: uppercase;">
        <label>Jenis Service:</label>
        <textarea id="editServiceType" rows="2"></textarea>
        <label>Biaya / Price (Rp):</label>
        <input type="number" id="editPrice" placeholder="Contoh: 150000">
        
        <button onclick="submitEdit()" style="background:#3b82f6; padding:10px; width:100%; border:none; border-radius:4px; color:#fff; font-weight:bold; cursor:pointer;">Simpan Perubahan</button>
        <button onclick="closeModal()" style="background:#475569; margin-top:10px; padding:8px; width:100%; border:none; border-radius:4px; color:#fff; cursor:pointer;">Batal</button>
    </div>
</div>

<script>
const API_SINGLE = "http://localhost:8080/api/queue";

const jsPlateCounts = <?php echo json_encode($plateCounts); ?>;

function filterTable() {
    const input = document.getElementById("searchPlate").value.toUpperCase();
    const table = document.getElementById("tableQueues");
    const tr = table.getElementsByTagName("tr");

    for (let i = 1; i < tr.length; i++) {
        const td = tr[i].getElementsByClassName("cell-plate")[0];
        if (td) {
            const txtValue = td.textContent || td.innerText;
            tr[i].style.display = txtValue.toUpperCase().indexOf(input) > -1 ? "" : "none";
        }
    }
}

async function advanceStatus(id, currentStatus) {
    let nextStatus = "";
    if (currentStatus === 'ANTRI') nextStatus = 'DIKERJAKAN';
    else if (currentStatus === 'DIKERJAKAN') nextStatus = 'SELESAI';
    else if (currentStatus === 'SELESAI') nextStatus = 'KELUAR';

    if (!nextStatus) return;

    const response = await fetch(`${API_SINGLE}?id=${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ status: nextStatus })
    });
    if (response.ok) location.reload();
}

function openEditModal(id, model, plate, service, price) {
    document.getElementById('editId').value = id;
    document.getElementById('editCarModel').value = model;
    document.getElementById('editLicensePlate').value = plate;
    document.getElementById('editServiceType').value = service;
    document.getElementById('editPrice').value = price; 
    document.getElementById('editModal').style.display = 'block';
}
function closeModal() { document.getElementById('editModal').style.display = 'none'; }

async function submitEdit() {
    const id = document.getElementById('editId').value;
    const car_model = document.getElementById('editCarModel').value;
    const license_plate = document.getElementById('editLicensePlate').value.toUpperCase();
    const service_type = document.getElementById('editServiceType').value;
    const inputPrice = parseInt(document.getElementById('editPrice').value) || 0;

    const response = await fetch(`${API_SINGLE}?id=${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ car_model, license_plate, service_type, price: inputPrice })
    });
    
    if (response.ok) {
        const totalKunjungan = jsPlateCounts[license_plate] || 0;
        
        if (totalKunjungan > 0 && totalKunjungan % 15 === 0 && inputPrice > 0) {
            const potongan = inputPrice * 0.10;
            const hargaAkhir = inputPrice - potongan;
            
            const formatRupiah = (num) => "Rp " + num.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ".");
            
            alert(`🎉 REWARD LOYALITAS!\n\nKendaraan dengan Plat Nomor [${license_plate}] berada pada hitungan kunjungan ke-${totalKunjungan}.\n\nMendapatkan potongan harga 10%!\nBiaya Awal: ${formatRupiah(inputPrice)}\nTotal Bayar Akhir: ${formatRupiah(hargaAkhir)}\n\n*Hitungan kupon diskon akan diulang dari awal pada kunjungan berikutnya.`);
        } else {
            alert("✓ Data track record & biaya berhasil diperbarui!");
        }
        location.reload();
    }
}

async function deleteQueue(id) {
    if(!confirm('Hapus data record kendaraan ini secara permanen dari database?')) return;
    const response = await fetch(`${API_SINGLE}?id=${id}`, { method: 'DELETE' });
    if (response.ok) document.getElementById(`row-${id}`).remove();
}
</script>
</body>
</html>