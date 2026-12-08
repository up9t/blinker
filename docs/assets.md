# Assets

## Assets Anatomy

**Overlay Layout**: if you're building an overlay assets, a layout that is shown when the break starts.

```bash
asset-name
├── optional-directory
│   └── img.png
├── img.png 
├── icon.png # or jpg, jpeg, NOT svg
├── script.js
├── index.html
├── LICENSE
└── manifest.json
```

**Audio**: if you're building an audio assets. An audio that is played when the break ends.

```bash
asset-name
├── audio
│   ├── audio1.ogg
│   └── audio2.mp3
├── icon.png # or jpg, jpeg, NOT svg
├── LICENSE
└── manifest.json
```

### manifest.json

```json
{
  "name": "unique-name",
  "displayName": "My Asset",
  "version": "1.0.0",
  "kind": "layout", // "layout" or "audio"
  "description": "short description",
  "keywords": ["cool"],
  "icon": "icon.png"
}
```

## Assets Loading Technical Details

1. The backend will start a http server in the background exposing path such as /api and /external.
2. The /external endpoint would serve static files/directories in the host machine, could be in the app local path or custom path.
3. When there is break time, the app will show an overlay window and load the selected "overlay" assets inside an `iframe`.
4. The external script assets communicates to the outside `iframe` through postMessage API using a given SDK.
5. When the break ends, play the selected "audio" assets.
