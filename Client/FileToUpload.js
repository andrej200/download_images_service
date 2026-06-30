export default class FileToUpload {
    // chunkSize = 10000
    // uploadUrl = 'http://192.168.31.70:8080/api/v1/photo'

    constructor(file, name, setPercent) {
        this.setPercent = setPercent ?? this.noop
        this.name = name
        this.chunkSize = 10000
        this.uploadUrl = 'http://192.168.31.70:8080/api/v1/photo'
        this.request = new XMLHttpRequest()
        this.request.overrideMimeType('application/octet-stream')
        this.file = file
        this.currentChunkStartByte = 0
        this.currentChunkFinalByte = this.chunkSize > this.file.size ? this.file.size : this.chunkSize
        // this.percentage = "0%"
    }

    noop() {}

    uploadFile() {
        this.request.open('POST', this.uploadUrl, true)

        console.log("Имя файла:",this.name," Размер:",this.file.size," Остаток:",this.currentChunkFinalByte)
        let chunk = this.file.slice(this.currentChunkStartByte, this.currentChunkFinalByte)
        this.request.setRequestHeader('Content-Range', `bytes ${this.currentChunkStartByte}-${this.currentChunkFinalByte}/${this.file.size}`)
        
        this.request.onload = () => {
            const remainingBytes = this.file.size - this.currentChunkFinalByte
            // this.percentage = ((this.currentChunkFinalByte / this.file.size) * 100).toFixed(0) + "%"
            console.log("Имя файла:",this.name," Процент:",((this.currentChunkFinalByte / this.file.size) * 100).toFixed(0) + "%")
            this.setPercent(((this.currentChunkFinalByte / this.file.size) * 100).toFixed(0) + "%")
                        
            if(this.currentChunkFinalByte === this.file.size) {
                // alert('Yay, download completed! Chao!')
                return
            } else if (remainingBytes < this.chunkSize) {
                this.currentChunkStartByte = this.currentChunkFinalByte
                this.currentChunkFinalByte = this.currentChunkStartByte + remainingBytes
            }
            else {
                this.currentChunkStartByte = this.currentChunkFinalByte
                this.currentChunkFinalByte = this.currentChunkStartByte + this.chunkSize
            }

            this.uploadFile()
        }

        const formData = new FormData()
        formData.append('file', chunk, this.file.name) 
        this.request.send(formData)
    }
}