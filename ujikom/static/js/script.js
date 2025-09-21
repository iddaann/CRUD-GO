document.addEventListener('DOMContentLoaded', () => {
    const assetForm = document.getElementById('assetForm');
    const assetTableBody = document.querySelector('#assetTable tbody');

    // Fungsi untuk memuat data asset
    async function loadAssets() {
        const response = await fetch('/assets');
        const assets = await response.json();
        assetTableBody.innerHTML = '';
        assets.forEach(asset => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${asset.id}</td>
                <td>${asset.name}</td>
                <td>${asset.description}</td>
                <td>${asset.location}</td>
                <td>${asset.status}</td>
                <td class="actions">
                    <button onclick="editAsset(${asset.id})">Edit</button>
                    <button onclick="deleteAsset(${asset.id})">Delete</button>
                </td>
            `;
            assetTableBody.appendChild(row);
        });
    }

    // Fungsi untuk menambah/mengupdate asset
    assetForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const id = document.getElementById('assetId').value;
        const asset = {
            name: document.getElementById('name').value,
            description: document.getElementById('description').value,
            location: document.getElementById('location').value,
            status: document.getElementById('status').value
        };

        const url = id ? `/assets/${id}` : '/assets';
        const method = id ? 'PUT' : 'POST';

        const response = await fetch(url, {
            method,
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(asset)
        });

        if (response.ok) {
            loadAssets();
            assetForm.reset();
            document.getElementById('assetId').value = '';
        }
    });

    // Fungsi untuk mengedit asset
    window.editAsset = async (id) => {
        const response = await fetch(`/assets/${id}`);
        const asset = await response.json();
        document.getElementById('assetId').value = asset.id;
        document.getElementById('name').value = asset.name;
        document.getElementById('description').value = asset.description;
        document.getElementById('location').value = asset.location;
        document.getElementById('status').value = asset.status;
    };

    // Fungsi untuk menghapus asset
    window.deleteAsset = async (id) => {
        const response = await fetch(`/assets/${id}`, {
            method: 'DELETE'
        });
        if (response.ok) {
            loadAssets();
        }
    };

    // Muat data saat halaman dimuat
    loadAssets();
});