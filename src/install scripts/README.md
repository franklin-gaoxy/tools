# install scripts instructions

> 所有脚本需要在开头写明适配系统 安装服务 和特殊说明

Demo:
```shell
#!/bin/bash

# System Info: 
# Service Info:
# Supported Command:
# Desc:

```


## Release package

`install_scripts.zip` contains the shell scripts, templates, and documentation from this directory. The scripts retain their paths and are executable after extraction.

Run `sudo make install` from the extracted `install_scripts` directory to copy `install-docker` to `/usr/local/bin` and `template.sh` to `/usr/local/share/install_scripts`. Set `PREFIX` to choose a different installation prefix.

Scripts Template:

[template.sh](https://github.com/franklin-gaoxy/tools/blob/main/src/install%20scripts/template.sh)
