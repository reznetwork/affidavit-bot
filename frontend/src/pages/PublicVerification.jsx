import { useState } from 'react';

export default function PublicVerification() {
  const [isDragging, setIsDragging] = useState(false);
  const [file, setFile] = useState(null);

  const handleDragOver = (e) => {
    e.preventDefault();
    setIsDragging(true);
  };

  const handleDragLeave = (e) => {
    e.preventDefault();
    setIsDragging(false);
  };

  const handleDrop = (e) => {
    e.preventDefault();
    setIsDragging(false);
    const droppedFile = e.dataTransfer.files[0];
    if (droppedFile) setFile(droppedFile);
  };

  const handleFileSelect = (e) => {
    const selectedFile = e.target.files[0];
    if (selectedFile) setFile(selectedFile);
  };

  return (
    <div className="min-h-screen bg-gray-100 p-8">
      <div className="max-w-xl mx-auto">
        <h1 className="text-2xl font-semibold text-gray-800 mb-6">Public Verification</h1>
        <p className="text-gray-600 mb-4">Upload a log file to verify its authenticity.</p>
        <div
          onDragOver={handleDragOver}
          onDragLeave={handleDragLeave}
          onDrop={handleDrop}
          className={"border-2 border-dashed border-gray-400 rounded-lg p-12 text-center transition-colors " + (isDragging ? "bg-gray-200" : "")}
        >
          <input
            type="file"
            id="file-input"
            className="hidden"
            accept=".log,.txt"
            onChange={handleFileSelect}
          />
          <label htmlFor="file-input" className="cursor-pointer block">
            {file ? (
              <p className="text-gray-700">{file.name}</p>
            ) : (
              <>
                <p className="text-gray-600 mb-2">Drag and drop your log file here</p>
                <p className="text-sm text-gray-500">or click to browse</p>
              </>
            )}
          </label>
        </div>
        {file && (
          <button
            className="mt-4 px-4 py-2 bg-gray-800 text-white rounded hover:bg-gray-700"
            onClick={() => setFile(null)}
          >
            Clear
          </button>
        )}
      </div>
    </div>
  );
}
