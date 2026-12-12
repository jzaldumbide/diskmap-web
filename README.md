# DiskMap Web — Visualizador de Disco por Categorías (QNAP QPKG & Docker)

Aplicación web ligera de estilo **GrandPerspective** (*Squarified Cushion Treemap* en 3D) escrita en **Go puro** (binario estático sin dependencias externas) con interfaz web embebida, diseñada para **QNAP TS-453D (`x86_64`)**, NAS ARM64 y Docker.

## Características
- **Treemap 3D acolchado (HTML5 Canvas HiDPI):** sombreado *cushion* estilo GrandPerspective, modo plano opcional y etiquetas adaptativas.
- **Clasificación automática por categorías:** Video, Fotos e Imágenes, Audio y Música, Documentos, Comprimidos e ISOs, Backups/VMs/BD, Código y Otros.
- **Navegación interactiva:** clic en cualquier bloque/carpeta para hacer *drill-down*, clic derecho para subir, breadcrumbs accesibles y barra inferior con ruta exacta y porcentaje.
- **Escaneo paralelo ultrarrápido + caché local:** progreso en tiempo real vía SSE (`EventSource`) y persistencia del último escaneo (`scan_cache.json`).
- **Buscador instantáneo y Top archivos más pesados:** resalta archivos en el mapa con solo pasar el mouse.
- **100% solo lectura:** nunca modifica ni borra archivos de tu NAS.
- **Bilingüe (ES / EN)** y tema **Claro / Oscuro / Sistema**.

## Instalación nativa en QNAP TS-453D (`.qpkg`)
1. Descarga **`DiskMapWeb_1.0.0_x86_64.qpkg`** desde la pestaña **Releases** de GitHub.
2. En QTS abre **App Center → Configuración (⚙) → General** y activa *"Permitir la instalación de aplicaciones sin una firma digital válida"*.
3. Haz clic en **Instalar manualmente** y selecciona el archivo `.qpkg`.
4. Abre **DiskMap Web** desde el escritorio de QTS o en `http://<IP-DE-TU-NAS>:8790`.

## Instalación con Docker (Container Station)
```yaml
services:
  diskmap-web:
    image: ghcr.io/jzaldumbide/diskmap-web:latest
    container_name: diskmap-web
    restart: unless-stopped
    ports:
      - "8790:8790"
    environment:
      - TZ=America/Guayaquil
    volumes:
      - diskmap_data:/data
      - /share/CACHEDEV1_DATA:/storage:ro

volumes:
  diskmap_data:
```
Luego abre `http://<IP-DE-TU-NAS>:8790`.

## Variables de entorno
| Variable | Valor por defecto | Descripción |
| :--- | :--- | :--- |
| `DISKMAP_PORT` | `8790` | Puerto HTTP del servidor web |
| `DISKMAP_DATA_DIR` | `/data` o `./data` | Carpeta donde se guarda `scan_cache.json` |
| `DISKMAP_ROOTS` | Auto-detectado | Rutas personalizadas separadas por coma (`Etiqueta\|/ruta`) |
