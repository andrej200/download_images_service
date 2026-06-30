import {upload} from "./upload.js"
import FileToUpload from "./FileToUpload.js"

upload ('#file', {
    multi: true,
    accept: ['.png', '.jpg', '.jpeg', '.gif'],
    onUpload(files, blocks) {
        files.forEach((file, index) => {
            const block = blocks[index].querySelector('.preview-info-progress')
            const setPercentage = percentage => {
                console.log(percentage)
                block.textContent = percentage
                block.style.width = percentage
                }
            const FTUinst = new FileToUpload(file, file.name, setPercentage)    
            FTUinst.uploadFile(setPercentage)
        })
    }
})