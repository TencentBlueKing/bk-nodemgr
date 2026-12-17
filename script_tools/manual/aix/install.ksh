#!/bin/ksh
# vim:ft=sh sts=4 ts=4 expandtab
#
# Manual Installation Script
#
# Usage:
#   /bin/ksh -c "$(perl -MLWP::Simple -e 'print(get(shift)||die)' -- 'http://your-server/api/v3/callback/workflow/node_install/get_manual_script/aix/OPER_INST_ID?action=ACTION_NAME')"
#
# Note: Placeholders in the script will be replaced by the server with actual values
#   - __BK_NODEMGR_OPERATION_INSTANCE_ID__: Operation instance ID
#   - __BK_NODEMGR_ACTION_NAME_REPORT_DETECT_INFO__: Action name for reporting detect info
#   - __BK_NODEMGR_ACTION_NAME_GET_EXEC_COMMAND__: Action name for getting execute command
#   - __BK_NODEMGR_CALLBACK_ADDRESS__: Callback server address
#   - __BK_NODEMGR_DOWNLOAD_ADDRESS__: Download server address for downloading installer

# Do not use set -e, handle errors manually for better control

# Message output function
function msg {
    typeset key="$1"
    shift

    case "$key" in
        error_detect_os) printf '%s\n' "Error: Failed to detect operating system type" >&2 ;;
        error_detect_cpu) printf '%s\n' "Error: Failed to detect CPU architecture" >&2 ;;
        info_system_detected) printf '%s\n' "Detected system info: OS=$1, CPU=$2, DIR=$3" ;;
        error_connect_server) printf '%s\n' "Error: Unable to connect to server $1" >&2 ;;
        error_report_failed) printf '%s\n' "Error: Failed to report detect info, HTTP status code: $1" >&2 ;;
        error_report_response) printf '%s\n' "Response: $1" >&2 ;;
        success_report_info) printf '%s\n' "Successfully reported detect info" ;;
        error_get_command_failed) printf '%s\n' "Error: Failed to get command, HTTP status code: $1" >&2 ;;
        error_get_command_response) printf '%s\n' "Response: $1" >&2 ;;
        error_get_command_empty) printf '%s\n' "Error: Command is empty or not ready yet" >&2 ;;
        error_get_command_timeout) printf '%s\n' "Error: Timeout waiting for command (max timeout: $1 seconds)" >&2 ;;
        info_download_installer) printf '%s\n' "Downloading installer..." ;;
        error_download_installer_failed) printf '%s\n' "Error: Failed to download installer, HTTP status code: $1" >&2 ;;
        error_download_installer_response) printf '%s\n' "Response: $1" >&2 ;;
        error_create_dir_failed) printf '%s\n' "Error: Failed to create directory $1" >&2 ;;
        success_download_installer) printf '%s\n' "Successfully downloaded installer to $1" ;;
        info_execute_command) printf '%s\n' "Executing command: $1" ;;
        success_command_executed) printf '%s\n' "Command executed successfully" ;;
        warning_command_exit_code) printf '%s\n' "Warning: Command returned non-zero exit code: $1" >&2 ;;
        info_start_install) printf '%s\n' "Starting manual installation process..." ;;
        info_oper_inst_id) printf '%s\n' "Operation instance ID: $1" ;;
        info_callback_server_url) printf '%s\n' "Callback server URL: $1" ;;
        info_download_server_url) printf '%s\n' "Download server URL: $1" ;;
        error_detect_failed) printf '%s\n' "Error: System info detection failed" >&2 ;;
        error_report_failed_main) printf '%s\n' "Error: Failed to report detect info" >&2 ;;
        info_start_get_commands) printf '%s\n' "Starting to get and execute installation commands..." ;;
        info_getting_command) printf '%s\n' "Getting command from server..." ;;
        info_no_command_ready) printf '%s\n' "Info: No command received for $1 consecutive times, installation may be completed or server is not ready yet" >&2 ;;
        info_exit_script) printf '%s\n' "Exiting script" >&2 ;;
        info_waiting_command) printf '%s\n' "Waiting for command... (waited ${1} seconds)" ;;
        error_get_execute_failed) printf '%s\n' "Error: Failed to get or execute command" >&2 ;;
        warning_max_attempts) printf '%s\n' "Warning: Reached maximum attempts ($1), exiting" >&2 ;;
    esac
}

# Get operation instance ID (placeholder in script template will be replaced)
OPER_INST_ID='__BK_NODEMGR_OPERATION_INSTANCE_ID__'

# Get action names (placeholders in script template will be replaced)
ACTION_NAME_REPORT_DETECT_INFO='__BK_NODEMGR_ACTION_NAME_REPORT_DETECT_INFO__'
ACTION_NAME_GET_EXEC_COMMAND='__BK_NODEMGR_ACTION_NAME_GET_EXEC_COMMAND__'

# Get callback server address (placeholder in script template will be replaced)
CALLBACK_SERVER_URL='__BK_NODEMGR_CALLBACK_ADDRESS__'

# Remove trailing slash from URL
CALLBACK_SERVER_URL="${CALLBACK_SERVER_URL%/}"

# Get download server address (placeholder in script template will be replaced)
DOWNLOAD_SERVER_URL='__BK_NODEMGR_DOWNLOAD_ADDRESS__'

# Remove trailing slash from URL
DOWNLOAD_SERVER_URL="${DOWNLOAD_SERVER_URL%/}"

# Encode key/value pairs as a JSON object with all string values safely escaped.
function build_json {
    perl -e '
        my @pairs;
        while (@ARGV >= 2) {
            my ($k, $v) = splice(@ARGV, 0, 2);
            for ($k, $v) {
                s/\\/\\\\/g;
                s/"/\\"/g;
                s/\x08/\\b/g;
                s/\x0c/\\f/g;
                s/\n/\\n/g;
                s/\r/\\r/g;
                s/\t/\\t/g;
                s/([\x00-\x1f])/sprintf("\\u%04x", ord($1))/ge;
            }
            push @pairs, qq("$k":"$v");
        }
        print "{", join(",", @pairs), "}";
    ' -- "$@"
}

# Return the response body followed by its status, or atomically write the body to a file.
function http_post {
    typeset url="$1"
    typeset body="$2"
    typeset output="${3:-}"
    perl -MFcntl -MLWP::UserAgent -MHTTP::Request -e '
        my ($url, $body, $output) = @ARGV;
        my $ua = LWP::UserAgent->new(timeout => 60);
        $ua->env_proxy;
        my $req = HTTP::Request->new(POST => $url);
        $req->header("Content-Type" => "application/json");
        $req->content($body);

        if (!length($output)) {
            my $res = $ua->request($req);
            if (($res->header("Client-Warning") || "") eq "Internal response") {
                print STDERR $res->status_line, "\n";
                exit 1;
            }
            print $res->content, "\n", $res->code;
            exit 0;
        }

        my ($tmp, $fh);
        for (1 .. 16) {
            my $cand = sprintf("%s.tmp.%d.%d", $output, $$, int(rand(1000000)));
            if (sysopen($fh, $cand, O_WRONLY | O_CREAT | O_EXCL, 0600)) {
                $tmp = $cand;
                last;
            }
        }
        if (!defined($tmp)) {
            print STDERR "Failed to create temporary file for $output: $!\n";
            exit 1;
        }
        binmode($fh);
        my $res = $ua->request($req, sub {
            print $fh $_[0] or die "Write failed: $!\n";
        });
        my $close_ok = close($fh);
        if (!$close_ok || ($res->header("Client-Warning") || "") eq "Internal response") {
            unlink($tmp);
            print STDERR $res->status_line, "\n";
            exit 1;
        }
        if ($res->code ne "200") {
            if (open(my $err_fh, "<", $tmp)) {
                local $/;
                my $err_body = <$err_fh>;
                close($err_fh);
                print STDERR "Response: $err_body\n" if defined($err_body) && length($err_body);
            }
            unlink($tmp);
            print $res->code;
            exit 0;
        }
        if (!rename($tmp, $output)) {
            my $err = $!;
            unlink($tmp);
            print STDERR "Failed to install $output: $err\n";
            exit 1;
        }
        print $res->code;
    ' -- "$url" "$body" "$output"
}

# Detect system information
function detect_system_info {
    # Detect OS type
    typeset os_type_raw
    os_type_raw=$(uname -s 2>/dev/null) || {
        msg error_detect_os
        return 1
    }
    if [ "$os_type_raw" != AIX ]; then
        msg error_detect_os
        return 1
    fi
    OS_TYPE="aix"

    # AIX uname -m returns a machine identifier, not the CPU architecture.
    typeset bitmode
    bitmode=$(getconf KERNEL_BITMODE 2>/dev/null)
    case "$bitmode" in
        64) CPU_ARCH="ppc64" ;;
        32) CPU_ARCH="ppc" ;;
        *) msg error_detect_cpu; return 1 ;;
    esac

    # Detect current working directory
    CONNECTION_DIR=$(pwd 2>/dev/null || echo "")
    if [ -z "$CONNECTION_DIR" ]; then
        CONNECTION_DIR="/tmp"
    fi

    msg info_system_detected "$OS_TYPE" "$CPU_ARCH" "$CONNECTION_DIR"
}

# Report detect information
function report_detect_info {
    typeset action_name="${ACTION_NAME_REPORT_DETECT_INFO}"
    typeset url="${CALLBACK_SERVER_URL}/api/v3/callback/workflow/node_install/report_detect_info"

    # Build JSON request body
    typeset json_body
    json_body=$(build_json \
        oper_inst_id "$OPER_INST_ID" \
        action_name "$action_name" \
        os_type "$OS_TYPE" \
        cpu_arch "$CPU_ARCH" \
        connection_dir "$CONNECTION_DIR" \
        err_msg "") || return 1

    # Send POST request
    typeset http_code
    typeset response
    if ! response=$(http_post "$url" "$json_body"); then
        msg error_connect_server "$url"
        return 1
    fi

    # Extract HTTP status code (last line)
    http_code=$(printf '%s\n' "$response" | tail -n 1)

    # Check HTTP status code
    if [ "$http_code" != "200" ] && [ "$http_code" != "201" ]; then
        msg error_report_failed "$http_code"
        msg error_report_response "$(printf '%s\n' "$response" | sed '$d')"
        return 1
    fi

    msg success_report_info
    return 0
}


# Download installer to specified path
function download_installer {
    typeset installer_path="$1"
    typeset url="${DOWNLOAD_SERVER_URL}/api/v3/download/installer"

    # Extract directory from installer path
    typeset installer_dir
    installer_dir=$(dirname -- "$installer_path")

    # Create directory if it doesn't exist
    if [ ! -d "$installer_dir" ]; then
        mkdir -p -- "$installer_dir" 2>/dev/null || {
            msg error_create_dir_failed "$installer_dir"
            return 1
        }
    fi

    # Build JSON request body
    typeset json_body
    json_body=$(build_json \
        os_type "$OS_TYPE" \
        cpu_arch "$CPU_ARCH") || return 1

    # Download installer file
    typeset http_code
    http_code=$(http_post "$url" "$json_body" "$installer_path") || http_code="000"

    # Check HTTP status code
    if [ "$http_code" != "200" ]; then
        msg error_download_installer_failed "$http_code"
        return 1
    fi

    # Make installer executable
    perl -e 'chmod(0700, $ARGV[0]) or die "chmod failed: $!\n"' -- "$installer_path" || return 1

    msg success_download_installer "$installer_path"
    return 0
}

# Get command from server
function get_command {
    typeset action_name="${ACTION_NAME_GET_EXEC_COMMAND}"
    typeset url="${CALLBACK_SERVER_URL}/api/v3/callback/workflow/node_install/get_manual_install_exec_command"

    # Build JSON request body
    typeset json_body
    json_body=$(build_json \
        oper_inst_id "$OPER_INST_ID" \
        action_name "$action_name") || return 1

    # Send POST request to get command
    typeset http_code
    typeset response
    if ! response=$(http_post "$url" "$json_body"); then
        msg error_connect_server "$url"
        return 1
    fi

    # Extract HTTP status code (last line)
    http_code=$(printf '%s\n' "$response" | tail -n 1)

    # Check HTTP status code
    if [ "$http_code" != "200" ]; then
        msg error_get_command_failed "$http_code"
        msg error_get_command_response "$(printf '%s\n' "$response" | sed '$d')"
        return 1
    fi

    # Extract installer_path and command (remove last line HTTP status code)
    # Note: The API returns plain text, first line is installer_path, second line is command
    typeset response_body
    response_body=$(printf '%s\n' "$response" | sed '$d')

    # Extract first line (installer_path) and second line (command)
    typeset installer_path
    typeset command
    installer_path=$(printf '%s\n' "$response_body" | sed -n '1p' | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
    command=$(printf '%s\n' "$response_body" | sed -n '2p' | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')

    # If installer_path or command is empty, it means not ready yet, return 2 to indicate need to continue waiting
    if [ -z "$installer_path" ] || [ -z "$command" ] || [ "$installer_path" = "null" ] || [ "$command" = "null" ] || [ "$installer_path" = '""' ] || [ "$command" = '""' ]; then
        return 2
    fi

    # Output installer_path and command (first line installer_path, second line command)
    printf '%s\n' "$installer_path"
    printf '%s\n' "$command"
    return 0
}

# Main function
function main {
    msg info_start_install
    msg info_oper_inst_id "$OPER_INST_ID"
    msg info_callback_server_url "$CALLBACK_SERVER_URL"
    msg info_download_server_url "$DOWNLOAD_SERVER_URL"

    # Detect system information
    if ! detect_system_info; then
        msg error_detect_failed
        exit 1
    fi

    # Report detect information
    if ! report_detect_info; then
        msg error_report_failed_main
        exit 1
    fi

    # Periodically get command until timeout or command is ready
    msg info_start_get_commands
    msg info_getting_command

    typeset max_timeout=300  # Maximum timeout in seconds
    typeset sleep_interval=1  # Wait 1 second between attempts
    typeset start_time
    start_time=$SECONDS
    typeset command=""

    while true; do
        # Check timeout
        typeset current_time
        current_time=$SECONDS
        typeset elapsed=$((current_time - start_time))

        if [ $elapsed -ge $max_timeout ]; then
            msg error_get_command_timeout "$max_timeout"
            exit 1
        fi

        # Try to get command
        typeset result
        result=$(get_command)
        typeset get_result=$?

        if [ $get_result -eq 0 ]; then
            # Command is ready - extract installer_path and command from result
            # get_command returns two lines: first line is installer_path, second line is command
            installer_path=$(printf '%s\n' "$result" | sed -n '1p')
            command=$(printf '%s\n' "$result" | sed -n '2p')
            break
        elif [ $get_result -eq 2 ]; then
            # Command not ready yet, continue waiting
            # Output prompt every 10 seconds
            if [ $((elapsed % 10)) -eq 0 ] && [ $elapsed -gt 0 ]; then
                msg info_waiting_command "$elapsed"
            fi
            sleep $sleep_interval
        else
            # Error occurred
            msg error_get_execute_failed
            exit 1
        fi
    done

    # installer_path and command are already extracted from get_command result
    if [ -z "$installer_path" ]; then
        msg error_get_execute_failed
        exit 1
    fi
    if [ -z "$command" ]; then
        msg error_get_execute_failed
        exit 1
    fi

    # Download installer to the path specified in command
    msg info_download_installer
    if ! download_installer "$installer_path"; then
        exit 1
    fi

    # Execute command once
    msg info_execute_command "$command"
    eval "$command"
    typeset exec_result=$?

    # Exit based on execution result
    if [ $exec_result -eq 0 ]; then
        msg success_command_executed
        exit 0
    else
        msg warning_command_exit_code "$exec_result"
        exit $exec_result
    fi
}

# Execute main function
main "$@"
